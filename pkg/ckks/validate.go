package ckks

import (
	"errors"

	"github.com/tuneinsight/lattigo/v6/ring"
	"github.com/tuneinsight/lattigo/v6/ring/ringqp"
	"github.com/tuneinsight/lattigo/v6/schemes/ckks"
)

func validatePoly(p ring.Poly, N int, moduli []uint64) error {
	if len(p.Coeffs) != len(moduli) {
		return errors.New("coeffs don't match moduli")
	}

	for i, row := range p.Coeffs {
		if len(row) != N {
			return errors.New("length of coeffs row does not match N")
		}

		qi := moduli[i]

		for _, c := range row {
			if c >= qi {
				return errors.New("coeff row element is not properly reduced")
			}
		}
	}

	return nil
}

func validatePolyQP(p ringqp.Poly, params ckks.Parameters) error {
	err := validatePoly(p.Q, params.N(), params.Q()[:params.MaxLevelQ()+1])
	if err != nil {
		return err
	}

	return validatePoly(p.P, params.N(), params.P()[:params.MaxLevelP()+1])
}
