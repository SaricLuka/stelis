package screens

type loginScreen struct{}

func (loginScreen) view() screenView {
	return screenView{
		header: string(login),
		body:   "Sign-in setup is coming next.",
	}
}
