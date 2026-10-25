package lexer

type HandlerState interface {
	init(*Scanner)
	handle(*Scanner)
	captureErrors(*Scanner)
}
