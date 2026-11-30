package main

import "fmt"

type formatter interface {
	format() string
}

type plainText struct {
	message string
}

type bold struct {
	message string
}

type code struct {
	message string
}

func (m plainText) format() string {
	return m.message
}

func (m bold) format() string {
	return fmt.Sprintf("**%s**", m.message)
}

func (m code) format() string {
	return fmt.Sprintf("`%s`", m.message)
}

// Don't Touch below this line

func sendMessage(format formatter) string {
	return format.format() // Adjusted to call Format without an argument
}
