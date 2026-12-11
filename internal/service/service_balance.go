package service

import "github.com/andidu/golang-practicum-project-01/internal/model/points"

func (s GMService) GetBalance(login string) (points.Points, error) {
	return s.store.GetBalance(login)
}
