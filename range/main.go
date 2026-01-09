package main

import "fmt"

// まず構造体と提供する機能を定義
type Range struct {
	lowerEndpoint int
	upperEndpoint int
}

func NewRange(lowerEndpoint int, upperEndpoint int) (Range, error) {
	if lowerEndpoint > upperEndpoint {
		return Range{}, fmt.Errorf("invalid range: lowerEndpoint > upperEndpoint")
	}

	return Range{
		lowerEndpoint: lowerEndpoint,
		upperEndpoint: upperEndpoint,
	}, nil
}

func (r *Range) toString() string {
	return fmt.Sprintf("[%d,%d]", r.lowerEndpoint, r.upperEndpoint)
}

func (r *Range) checkInRange(num int) bool {
	if num < r.lowerEndpoint || num > r.upperEndpoint {
		return false
	}

	return true
}
