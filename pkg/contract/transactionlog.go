package contract

import (
	"math"
	"slices"
)

// TransactionLog is one purchase record in plaintext, as packed into a single
// ciphertext by EncryptTransactionLog. The string fields are short
// identifiers; each 6 bytes take one slot.
type TransactionLog struct {
	// Id is the transaction ID, e.g. a ULID.
	Id string
	// ProductNumber identifies the product, e.g. "P001".
	ProductNumber string
	// Quantity is the number of items bought.
	Quantity int
	// DiscountNumber identifies the discount, e.g. "COMBO" or "NONE".
	DiscountNumber string
	// IsNoisy is set by DecryptTransactionLog when some decrypted slot was more
	// than WarnNoiseTolerance away from an integer. The values are still the
	// rounded best guess. It is ignored by EncryptTransactionLog.
	IsNoisy bool
}

// TransactionLogMagicNumber0 is stored in slot 0 of every encrypted
// transaction log so DecryptTransactionLog can recognize the format.
const TransactionLogMagicNumber0 int = 515710 // SISTL0

// EncryptTransactionLog packs log into one vector and encrypts it with
// encryptor, any value with an EncryptVector([]float64) (CT, error) method
// (such as ckks.ServerCrypto or ckks.ClientCrypto). The vector layout is:
// magic number, total length, then each string as its length followed by its
// packed chunks, with the quantity between product and discount. It returns
// the ciphertext, or the encryptor's error.
func EncryptTransactionLog[CT any](encryptor encryptor[CT], log TransactionLog) (CT, error) {
	logId := encodeString(log.Id)
	productNumber := encodeString(log.ProductNumber)
	discountNumber := encodeString(log.DiscountNumber)

	vectorSize := len(logId) + len(productNumber) + len(discountNumber) + 6

	vector := slices.Concat(
		[]float64{float64(TransactionLogMagicNumber0)},
		[]float64{float64(vectorSize)},
		[]float64{float64(len(logId))},
		logId,
		[]float64{float64(len(productNumber))},
		productNumber,
		[]float64{float64(log.Quantity)},
		[]float64{float64(len(discountNumber))},
		discountNumber,
	)

	return encryptor.EncryptVector(vector)
}

// WarnNoiseTolerance is the largest distance from an integer that a decrypted
// slot may have before TransactionLog.IsNoisy is set.
const WarnNoiseTolerance float64 = 0.25

// MaxNoiseTolerance is the largest distance from an integer that a decrypted
// slot may have before DecryptTransactionLog gives up with ErrTooNoisy.
const MaxNoiseTolerance float64 = 0.4

// DecryptTransactionLog reverses EncryptTransactionLog. decryptor is any value
// with a DecryptVector(CT, int) ([]float64, error) method (such as
// ckks.ClientCrypto) and ciphertext is its output. It returns the log, with
// IsNoisy set if the values were close to unreadable. It fails with
// ErrMagicNumberMismatch if the ciphertext is not a transaction log,
// ErrUnexpectedEndOfVector if a length field points past the end, ErrTooNoisy
// if a slot is beyond MaxNoiseTolerance, or the decryptor's own error.
func DecryptTransactionLog[CT any](decryptor decryptor[CT], ciphertext CT) (TransactionLog, error) {
	seedValues, err := decryptor.DecryptVector(ciphertext, 2)
	if err != nil {
		return TransactionLog{}, err
	}

	if len(seedValues) < 2 {
		return TransactionLog{}, ErrUnexpectedEndOfVector
	}

	if int(math.Round(seedValues[0])) != TransactionLogMagicNumber0 {
		return TransactionLog{}, ErrMagicNumberMismatch
	}

	vectorSize := int(math.Round(seedValues[1]))
	if vectorSize < 2 {
		return TransactionLog{}, ErrUnexpectedEndOfVector
	}

	values, err := decryptor.DecryptVector(ciphertext, vectorSize)
	if err != nil {
		return TransactionLog{}, err
	}

	// Read Log ID

	offset := 2
	if offset+1 > len(values) {
		return TransactionLog{}, ErrUnexpectedEndOfVector
	}

	logIdSizeValue := values[offset]
	logIdSize := int(math.Round(logIdSizeValue))

	offset += 1
	if offset+logIdSize > len(values) {
		return TransactionLog{}, ErrUnexpectedEndOfVector
	}

	logIdValues := values[offset : offset+logIdSize]
	logId := decodeString(logIdValues)

	// Read Product Number

	offset += logIdSize
	if offset+1 > len(values) {
		return TransactionLog{}, ErrUnexpectedEndOfVector
	}

	productNumberSizeValue := values[offset]
	productNumberSize := int(math.Round(productNumberSizeValue))

	offset += 1
	if offset+productNumberSize > len(values) {
		return TransactionLog{}, ErrUnexpectedEndOfVector
	}

	productNumberValues := values[offset : offset+productNumberSize]
	productNumber := decodeString(productNumberValues)

	// Read Quantity

	offset += productNumberSize
	if offset+1 > len(values) {
		return TransactionLog{}, ErrUnexpectedEndOfVector
	}

	quantityValue := values[offset]
	quantity := int(math.Round(quantityValue))

	// Read Discount Number

	offset += 1
	if offset+1 > len(values) {
		return TransactionLog{}, ErrUnexpectedEndOfVector
	}

	discountNumberSizeValue := values[offset]
	discountNumberSize := int(math.Round(discountNumberSizeValue))

	offset += 1
	if offset+discountNumberSize > len(values) {
		return TransactionLog{}, ErrUnexpectedEndOfVector
	}

	discountNumberValues := values[offset : offset+discountNumberSize]
	discountNumber := decodeString(discountNumberValues)

	noiseSources := slices.Concat(
		[]float64{
			logIdSizeValue,
			productNumberSizeValue,
			discountNumberSizeValue,
			quantityValue,
		},
		logIdValues,
		productNumberValues,
		discountNumberValues,
	)

	maxNoise := getMaxNoise(noiseSources)
	isNoisy := maxNoise > WarnNoiseTolerance

	if maxNoise > MaxNoiseTolerance {
		return TransactionLog{}, ErrTooNoisy
	}

	return TransactionLog{
		Id:             logId,
		ProductNumber:  productNumber,
		Quantity:       quantity,
		DiscountNumber: discountNumber,
		IsNoisy:        isNoisy,
	}, nil
}
