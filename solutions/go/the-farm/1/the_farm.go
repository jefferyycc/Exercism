package thefarm

import (
	"errors"
	"fmt"
)

func DivideFood(fc FodderCalculator, cows int) (float64, error) {
	fa, err := fc.FodderAmount(cows)
	if err != nil {
		return 0, err
	}

	ff, err := fc.FatteningFactor()
	if err != nil {
		return 0, err
	}

	res := fa * ff / float64(cows)
	return res, nil
}

func ValidateInputAndDivideFood(fc FodderCalculator, cows int) (float64, error) {
	if cows <= 0 {
		return 0, errors.New("invalid number of cows")
	}

	return DivideFood(fc, cows)
}

func ValidateNumberOfCows(cows int) error {
	if cows < 0 {
		return fmt.Errorf("%d cows are invalid: there are no negative cows", cows)
	}

	if cows == 0 {
		return fmt.Errorf("%d cows are invalid: no cows don't need food", cows)
	}

	return nil
}
