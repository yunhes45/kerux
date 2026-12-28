package service

import "errors"

var (
	ErrInvalidRequest = errors.New("잘못된 요청")
	ErrNotFound       = errors.New("찾을 수 없음")
)
