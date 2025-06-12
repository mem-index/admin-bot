package meme

type Status string

const (
	VERIFIED   = Status("VERIFIED")
	UNVERIFIED = Status("UNVERIFIED")
	REJECTED   = Status("REJECTED")
)

type UserView struct {
	Link string
}
