package domain

import "errors"

// 유스케이스 계층이 반환하는 센티널 에러. transport 계층에서 HTTP 상태로 매핑한다.
var (
	ErrNotFound     = errors.New("resource not found")
	ErrConflict     = errors.New("resource already exists")
	ErrInvalidInput = errors.New("invalid input")
	ErrUnauthorized = errors.New("unauthorized")
	ErrForbidden    = errors.New("forbidden")
	ErrTooMany      = errors.New("too many requests")

	// ErrReauth 는 공급자 토큰이 만료 · 철회돼 사용자가 다시 연결해야 할 때다.
	ErrReauth = errors.New("reconnect required")
	// ErrNotMonetized 는 수익 지표를 요청했지만 채널이 파트너 프로그램에 없을 때다 (YouTube 403).
	ErrNotMonetized = errors.New("channel not monetized")
)
