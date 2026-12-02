package ckks

import (
	"fmt"

	"github.com/tuneinsight/lattigo/v6/core/rlwe"
	"github.com/tuneinsight/lattigo/v6/schemes/ckks"
)

type Evaluator struct {
	sc        ServerCrypto
	evaluator ckks.Evaluator
}

func (sc ServerCrypto) NewEvaluator() Evaluator {
	params := sc.PublicKeyset().Profile().params
	evks := rlwe.NewMemEvaluationKeySet(&sc.pks.rlk.value)
	evaluator := ckks.NewEvaluator(params, evks)

	return Evaluator{
		sc:        sc,
		evaluator: *evaluator,
	}
}

func (e Evaluator) ServerCrypto() ServerCrypto {
	return e.sc
}

func (e Evaluator) AddFull(a Ciphertext, b Ciphertext) (Ciphertext, error) {
	c1, c2, err := e.fullTransform(a, b)
	if err != nil {
		return Ciphertext{}, err
	}

	ciphertext, err := e.evaluator.AddNew(&c1, &c2)
	if err != nil {
		return Ciphertext{}, fmt.Errorf("%w: %w", ErrEvaluation, err)
	}

	return e.encode(*ciphertext), nil
}

func (e Evaluator) AddPartial(a Ciphertext, b []float64) (Ciphertext, error) {
	c, _, err := e.partialTransform(a, b)
	if err != nil {
		return Ciphertext{}, err
	}

	ciphertext, err := e.evaluator.AddNew(&c, b)
	if err != nil {
		return Ciphertext{}, fmt.Errorf("%w: %w", ErrEvaluation, err)
	}

	return e.encode(*ciphertext), nil
}

func (e Evaluator) AddSingle(a Ciphertext, b float64) (Ciphertext, error) {
	c, _, err := e.singleTransform(a, b)
	if err != nil {
		return Ciphertext{}, err
	}

	ciphertext, err := e.evaluator.AddNew(&c, []float64{b})
	if err != nil {
		return Ciphertext{}, fmt.Errorf("%w: %w", ErrEvaluation, err)
	}

	return e.encode(*ciphertext), nil
}

func (e Evaluator) SubFull(a Ciphertext, b Ciphertext) (Ciphertext, error) {
	c1, c2, err := e.fullTransform(a, b)
	if err != nil {
		return Ciphertext{}, err
	}

	ciphertext, err := e.evaluator.SubNew(&c1, &c2)
	if err != nil {
		return Ciphertext{}, fmt.Errorf("%w: %w", ErrEvaluation, err)
	}

	return e.encode(*ciphertext), nil
}

func (e Evaluator) SubPartial(a Ciphertext, b []float64) (Ciphertext, error) {
	c, _, err := e.partialTransform(a, b)
	if err != nil {
		return Ciphertext{}, err
	}

	ciphertext, err := e.evaluator.SubNew(&c, b)
	if err != nil {
		return Ciphertext{}, fmt.Errorf("%w: %w", ErrEvaluation, err)
	}

	return e.encode(*ciphertext), nil
}

func (e Evaluator) SubSingle(a Ciphertext, b float64) (Ciphertext, error) {
	c, _, err := e.singleTransform(a, b)
	if err != nil {
		return Ciphertext{}, err
	}

	ciphertext, err := e.evaluator.SubNew(&c, []float64{b})
	if err != nil {
		return Ciphertext{}, fmt.Errorf("%w: %w", ErrEvaluation, err)
	}

	return e.encode(*ciphertext), nil
}

func (e Evaluator) MulFull(a Ciphertext, b Ciphertext) (Ciphertext, error) {
	c1, c2, err := e.fullTransform(a, b)
	if err != nil {
		return Ciphertext{}, err
	}

	ciphertext, err := e.evaluator.MulRelinNew(&c1, &c2)
	if err != nil {
		return Ciphertext{}, fmt.Errorf("%w: %w", ErrEvaluation, err)
	}

	err = e.evaluator.Rescale(ciphertext, ciphertext)
	if err != nil {
		return Ciphertext{}, fmt.Errorf("%w: %w", ErrExhausted, err)
	}

	return e.encode(*ciphertext), nil
}

func (e Evaluator) MulPartial(a Ciphertext, b []float64) (Ciphertext, error) {
	c, _, err := e.partialTransform(a, b)
	if err != nil {
		return Ciphertext{}, err
	}

	ciphertext, err := e.evaluator.MulRelinNew(&c, b)
	if err != nil {
		return Ciphertext{}, fmt.Errorf("%w: %w", ErrEvaluation, err)
	}

	err = e.evaluator.Rescale(ciphertext, ciphertext)
	if err != nil {
		return Ciphertext{}, fmt.Errorf("%w: %w", ErrExhausted, err)
	}

	return e.encode(*ciphertext), nil
}

func (e Evaluator) MulSingle(a Ciphertext, b float64) (Ciphertext, error) {
	c, _, err := e.singleTransform(a, b)
	if err != nil {
		return Ciphertext{}, err
	}

	ciphertext, err := e.evaluator.MulRelinNew(&c, []float64{b})
	if err != nil {
		return Ciphertext{}, fmt.Errorf("%w: %w", ErrEvaluation, err)
	}

	err = e.evaluator.Rescale(ciphertext, ciphertext)
	if err != nil {
		return Ciphertext{}, fmt.Errorf("%w: %w", ErrExhausted, err)
	}

	return e.encode(*ciphertext), nil
}

func (e Evaluator) fullTransform(a Ciphertext, b Ciphertext) (rlwe.Ciphertext, rlwe.Ciphertext, error) {
	err := e.ServerCrypto().Verify(a)
	if err != nil {
		return rlwe.Ciphertext{}, rlwe.Ciphertext{}, err
	}

	err = e.ServerCrypto().Verify(b)
	if err != nil {
		return rlwe.Ciphertext{}, rlwe.Ciphertext{}, err
	}

	c1 := a.value
	c2 := b.value
	if c1.Level() > c2.Level() {
		c1 = *c1.CopyNew()

		err = e.evaluator.SetScale(&c1, c2.Scale)
		if err != nil {
			return rlwe.Ciphertext{}, rlwe.Ciphertext{}, fmt.Errorf("%w: %w", ErrEvaluation, err)
		}

		diff := c1.Level() - c2.Level()
		e.evaluator.DropLevel(&c1, diff)
	} else if c1.Level() < c2.Level() {
		c2 = *c2.CopyNew()

		err = e.evaluator.SetScale(&c2, c1.Scale)
		if err != nil {
			return rlwe.Ciphertext{}, rlwe.Ciphertext{}, fmt.Errorf("%w: %w", ErrEvaluation, err)
		}

		diff := c2.Level() - c1.Level()
		e.evaluator.DropLevel(&c2, diff)
	}

	return c1, c2, nil
}

func (e Evaluator) partialTransform(a Ciphertext, b []float64) (rlwe.Ciphertext, []float64, error) {
	err := e.ServerCrypto().Verify(a)
	if err != nil {
		return rlwe.Ciphertext{}, nil, err
	}

	if len(b) > e.sc.pks.profile.params.MaxSlots() {
		return rlwe.Ciphertext{}, nil, ErrInvalidArgument
	}

	return a.value, b, nil
}

func (e Evaluator) singleTransform(a Ciphertext, b float64) (rlwe.Ciphertext, float64, error) {
	err := e.ServerCrypto().Verify(a)
	if err != nil {
		return rlwe.Ciphertext{}, 0, err
	}

	return a.value, b, nil
}

func (e Evaluator) encode(c rlwe.Ciphertext) Ciphertext {
	return Ciphertext{
		profile: e.sc.pks.profile,
		value:   c,
	}
}
