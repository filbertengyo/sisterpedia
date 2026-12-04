package contract

import (
	"errors"
	"fmt"
	"math"
	"reflect"
	"testing"
)

type noisyCodec struct {
	noise float64
}

func (c noisyCodec) EncryptVector(values []float64) ([]float64, error) {
	return values, nil
}

func (c noisyCodec) DecryptVector(ciphertext []float64, size int) ([]float64, error) {
	plaintext := make([]float64, size)
	for i := range size {
		if i < len(ciphertext) {
			plaintext[i] = ciphertext[i] + c.noise
		}
	}
	return plaintext, nil
}

func sampleLog(n int) TransactionLog {
	log := TransactionLog{Id: "01JABCDEF0123456789XYZ"}
	discounts := []string{"NONE", "DISC10", "FLAT500", "COMBO"}
	for i := range n {
		log.Items = append(log.Items, TransactionItem{
			ProductNumber:  fmt.Sprintf("P%03d", i+1),
			Quantity:       i*7 + 1,
			DiscountNumber: discounts[i%len(discounts)],
		})
	}
	return log
}

func TestTransactionLogEncryptionRoundTrip(t *testing.T) {
	codec := noisyCodec{noise: WarnNoiseTolerance - 0.1}

	for _, n := range []int{1, 2, 16, 100} {
		log := sampleLog(n)

		ciphertext, err := EncryptTransactionLog(codec, log)
		if err != nil {
			t.Fatalf("%d items: error during encryption: %v", n, err)
		}

		decrypted, err := DecryptTransactionLog(codec, ciphertext)
		if err != nil {
			t.Fatalf("%d items: error during decryption: %v", n, err)
		}

		if !reflect.DeepEqual(log, decrypted) {
			t.Errorf("%d items: decrypted log %+v is not equal to %+v", n, decrypted, log)
		}
	}
}

func TestTransactionLogEmptyStrings(t *testing.T) {
	codec := noisyCodec{}
	log := TransactionLog{Items: []TransactionItem{{Quantity: 3}, {ProductNumber: "P002"}}}

	ciphertext, err := EncryptTransactionLog(codec, log)
	if err != nil {
		t.Fatal(err)
	}

	decrypted, err := DecryptTransactionLog(codec, ciphertext)
	if err != nil {
		t.Fatal(err)
	}

	if !reflect.DeepEqual(log, decrypted) {
		t.Errorf("decrypted log %+v is not equal to %+v", decrypted, log)
	}
}

func TestTransactionLogSlotLayout(t *testing.T) {
	vector, err := EncryptTransactionLog(noisyCodec{}, TransactionLog{
		Id:    "T1",
		Items: []TransactionItem{{"P001", 2, "COMBO"}, {"P002", 1, "NONE"}},
	})
	if err != nil {
		t.Fatal(err)
	}

	// magic, total, id(1+1), count, 2 x (product(1+1), qty, discount(1+1))
	if len(vector) != 2+2+1+2*5 || int(vector[0]) != TransactionLogMagicNumber1 || int(vector[1]) != len(vector) {
		t.Errorf("unexpected layout: %v", vector)
	}

	if int(vector[4]) != 2 {
		t.Errorf("item count slot = %v, want 2", vector[4])
	}
}

func TestTransactionLogRejectsNoItems(t *testing.T) {
	codec := noisyCodec{}

	for _, items := range [][]TransactionItem{nil, {}} {
		if _, err := EncryptTransactionLog(codec, TransactionLog{Id: "T1", Items: items}); !errors.Is(err, ErrNoItems) {
			t.Errorf("encrypting %#v: got %v, want ErrNoItems", items, err)
		}
	}

	// a hand-made log with count 0
	vector := []float64{float64(TransactionLogMagicNumber1), 5, 0, 0, 0}
	if _, err := DecryptTransactionLog(codec, vector); !errors.Is(err, ErrNoItems) {
		t.Errorf("decrypting count 0: got %v, want ErrNoItems", err)
	}
}

func TestTransactionLogNoisyDecryption(t *testing.T) {
	codec := noisyCodec{noise: MaxNoiseTolerance - 0.1}

	ciphertext, err := EncryptTransactionLog(codec, sampleLog(3))
	if err != nil {
		t.Fatalf("error during encryption: %v", err)
	}

	noisyLog, err := DecryptTransactionLog(codec, ciphertext)
	if err != nil {
		t.Fatalf("error during decryption: %v", err)
	}

	if !noisyLog.IsNoisy {
		t.Error("noisy log is not reported")
	}
}

func TestTransactionLogVeryNoisyDecryption(t *testing.T) {
	codec := noisyCodec{noise: MaxNoiseTolerance + 0.05}

	ciphertext, err := EncryptTransactionLog(codec, sampleLog(3))
	if err != nil {
		t.Fatalf("error during encryption: %v", err)
	}

	_, err = DecryptTransactionLog(codec, ciphertext)
	if !errors.Is(err, ErrTooNoisy) {
		t.Errorf("very noisy ciphertext: got %v, want ErrTooNoisy", err)
	}
}

func TestTransactionLogNoiseInLastItem(t *testing.T) {
	vector, err := EncryptTransactionLog(noisyCodec{}, sampleLog(4))
	if err != nil {
		t.Fatal(err)
	}

	vector[len(vector)-1] += MaxNoiseTolerance + 0.05
	if _, err := DecryptTransactionLog(noisyCodec{}, vector); !errors.Is(err, ErrTooNoisy) {
		t.Errorf("noise in the last slot: got %v, want ErrTooNoisy", err)
	}
}

func TestTransactionLogRejectsMalformedVectors(t *testing.T) {
	codec := noisyCodec{}

	good, err := EncryptTransactionLog(codec, sampleLog(3))
	if err != nil {
		t.Fatal(err)
	}

	withTotal := func(v []float64) []float64 {
		v[1] = float64(len(v))
		return v
	}

	for n := 2; n < len(good); n++ {
		truncated := withTotal(append([]float64{}, good[:n]...))
		if _, err := DecryptTransactionLog(codec, truncated); !errors.Is(err, ErrInvalidTransactionLog) {
			t.Errorf("truncated to %d slots: got %v, want ErrInvalidTransactionLog", n, err)
		}
	}

	countSlot := 2 + 1 + int(good[2]) // after magic, total and the id field

	cases := []struct {
		name string
		edit func(v []float64) []float64
		want error
	}{
		{"old single-item magic number", func(v []float64) []float64 { v[0] = 515710; return v }, ErrMagicNumberMismatch},
		{"total below the header", func(v []float64) []float64 { v[1] = 1; return v }, ErrUnexpectedEndOfVector},
		{"count larger than the vector", func(v []float64) []float64 { v[countSlot] = 4; return v }, ErrUnexpectedEndOfVector},
		{"huge count", func(v []float64) []float64 { v[countSlot] = math.MaxInt32; return v }, ErrUnexpectedEndOfVector},
		{"negative count", func(v []float64) []float64 { v[countSlot] = -1; return v }, ErrNoItems},
		{"count smaller than the items", func(v []float64) []float64 { v[countSlot] = 2; return v }, ErrTrailingData},
		{"trailing slot", func(v []float64) []float64 { return withTotal(append(v, 0)) }, ErrTrailingData},
		{"negative string length", func(v []float64) []float64 { v[countSlot+1] = -1; return v }, ErrUnexpectedEndOfVector},
	}

	for _, c := range cases {
		v := c.edit(append([]float64{}, good...))
		if _, err := DecryptTransactionLog(codec, v); !errors.Is(err, c.want) {
			t.Errorf("%s: got %v, want %v", c.name, err, c.want)
		}
	}
}
