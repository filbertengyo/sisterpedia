package contract

import (
	"math"
	"slices"
)

// TransactionItem is one line of a purchase: a product, how many of it, and
// the discount applied to that line.
type TransactionItem struct {
	// ProductNumber identifies the product, e.g. "P001".
	ProductNumber string
	// Quantity is the number of units bought.
	Quantity int
	// DiscountNumber identifies the discount, e.g. "COMBO" or "NONE".
	DiscountNumber string
}

// TransactionLog is one purchase record in plaintext, as packed into a single
// ciphertext by EncryptTransactionLog. It holds every item of the order. The
// string fields are short identifiers; each 6 bytes take one slot.
type TransactionLog struct {
	// Id is the transaction ID, e.g. a ULID.
	Id string
	// Items are the order's lines, in order. There is at least one.
	Items []TransactionItem
	// IsNoisy is set by DecryptTransactionLog when some decrypted slot was more
	// than WarnNoiseTolerance away from an integer. The values are still the
	// rounded best guess. It is ignored by EncryptTransactionLog.
	IsNoisy bool
}

// TransactionLogMagicNumber1 is stored in slot 0 of every encrypted
// transaction log so DecryptTransactionLog can recognize the format.
const TransactionLogMagicNumber1 int = 515711 // SISTL1

const minItemSlots = 3

// EncryptTransactionLog packs log into one vector and encrypts it with
// encryptor, any value with an EncryptVector([]float64) (CT, error) method
// (such as ckks.ServerCrypto or ckks.ClientCrypto).
func EncryptTransactionLog[CT any](encryptor encryptor[CT], log TransactionLog) (CT, error) {
	if len(log.Items) == 0 {
		var zero CT
		return zero, ErrNoItems
	}

	body := slices.Concat(encodeField(log.Id), []float64{float64(len(log.Items))})
	for _, item := range log.Items {
		body = slices.Concat(body,
			encodeField(item.ProductNumber),
			[]float64{float64(item.Quantity)},
			encodeField(item.DiscountNumber),
		)
	}

	header := []float64{float64(TransactionLogMagicNumber1), float64(len(body) + 2)}

	return encryptor.EncryptVector(slices.Concat(header, body))
}

func encodeField(s string) []float64 {
	chunks := encodeString(s)
	return slices.Concat([]float64{float64(len(chunks))}, chunks)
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
// ErrMagicNumberMismatch if the ciphertext is not a transaction log (of this
// format), ErrUnexpectedEndOfVector if a length or the item count points past
// the end, ErrNoItems if the log holds no item, ErrTrailingData if the vector
// is longer than its items, ErrTooNoisy if a slot is beyond
// MaxNoiseTolerance, or the decryptor's own error.
func DecryptTransactionLog[CT any](decryptor decryptor[CT], ciphertext CT) (TransactionLog, error) {
	seedValues, err := decryptor.DecryptVector(ciphertext, 2)
	if err != nil {
		return TransactionLog{}, err
	}

	if len(seedValues) < 2 {
		return TransactionLog{}, ErrUnexpectedEndOfVector
	}

	if int(math.Round(seedValues[0])) != TransactionLogMagicNumber1 {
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

	r := &reader{values: values, pos: 2}
	log, err := readTransactionLog(r)
	if err != nil {
		return TransactionLog{}, err
	}

	maxNoise := getMaxNoise(r.read)
	if maxNoise > MaxNoiseTolerance {
		return TransactionLog{}, ErrTooNoisy
	}

	log.IsNoisy = maxNoise > WarnNoiseTolerance

	return log, nil
}

func readTransactionLog(r *reader) (TransactionLog, error) {
	id, err := r.str()
	if err != nil {
		return TransactionLog{}, err
	}

	count, err := r.int()
	if err != nil {
		return TransactionLog{}, err
	}

	if count < 1 {
		return TransactionLog{}, ErrNoItems
	}

	if count > r.remaining()/minItemSlots {
		return TransactionLog{}, ErrUnexpectedEndOfVector
	}

	items := make([]TransactionItem, count)
	for i := range items {
		items[i].ProductNumber, err = r.str()
		if err != nil {
			return TransactionLog{}, err
		}

		items[i].Quantity, err = r.int()
		if err != nil {
			return TransactionLog{}, err
		}

		items[i].DiscountNumber, err = r.str()
		if err != nil {
			return TransactionLog{}, err
		}
	}

	if r.remaining() != 0 {
		return TransactionLog{}, ErrTrailingData
	}

	return TransactionLog{Id: id, Items: items}, nil
}

type reader struct {
	values []float64
	pos    int
	read   []float64
}

func (r *reader) remaining() int {
	return len(r.values) - r.pos
}

func (r *reader) take(n int) ([]float64, error) {
	if n < 0 || n > r.remaining() {
		return nil, ErrUnexpectedEndOfVector
	}

	values := r.values[r.pos : r.pos+n]
	r.pos += n
	r.read = append(r.read, values...)

	return values, nil
}

func (r *reader) int() (int, error) {
	values, err := r.take(1)
	if err != nil {
		return 0, err
	}

	return int(math.Round(values[0])), nil
}

func (r *reader) str() (string, error) {
	size, err := r.int()
	if err != nil {
		return "", err
	}

	chunks, err := r.take(size)
	if err != nil {
		return "", err
	}

	return decodeString(chunks), nil
}
