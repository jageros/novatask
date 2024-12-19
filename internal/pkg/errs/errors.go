package errs

func Success() error {
	return New(ErrSucceed, "ok")
}
