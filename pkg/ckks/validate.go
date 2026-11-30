package ckks

import (
	"github.com/filbertengyo/sisterpedia/pkg/util"
	"github.com/tuneinsight/lattigo/v6/ring"
	"github.com/tuneinsight/lattigo/v6/ring/ringqp"
	"github.com/tuneinsight/lattigo/v6/schemes/ckks"
)

func validatePoly(p ring.Poly, N int, moduli []uint64) error {
	if len(p.Coeffs) != len(moduli) {
		return util.NewEmbeddedError("coeffs don't match moduli", ErrInvalidPolynomial)
	}

	for i, row := range p.Coeffs {
		if len(row) != N {
			return util.NewEmbeddedError("length of coeffs row does not match N", ErrInvalidPolynomial)
		}

		qi := moduli[i]

		for _, c := range row {
			if c >= qi {
				return util.NewEmbeddedError("coeff row element is not properly reduced", ErrInvalidPolynomial)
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
