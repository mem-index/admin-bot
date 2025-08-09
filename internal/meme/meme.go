package meme

import (
	"regexp"
	"strings"

	"github.com/google/uuid"
)

type Status string

const (
	VERIFIED   = Status("VERIFIED")
	UNVERIFIED = Status("UNVERIFIED")
	REJECTED   = Status("REJECTED")
)

var (
	reg      = regexp.MustCompile(`[^a-zа-яё0-9\s]`)
	spaceReg = regexp.MustCompile(`\s+`)
)

type UserView struct {
	Link string
}

type Meme struct {
	Id     uuid.UUID
	Status Status
	Link   string
	Tags   []string
	OCR    []string
	Resume []string
}

func (m Meme) Caption() string {
	return strings.Join(m.Tags, " ")
}

func (m Meme) Recognised() string {
	return strings.Join(m.OCR, " ")
}

func (m *Meme) Approve() {
	m.Status = VERIFIED
	m.Resume = append(m.Resume, m.Tags...)
	m.Resume = append(m.Resume, m.OCR...)
}

func (m *Meme) Reject() {
	m.Status = REJECTED
}

func (m *Meme) Edit(txt string) {
	m.Resume = processText(txt)
}

func processText(text string) []string {
	// Приводим текст к нижнему регистру
	lowerText := strings.ToLower(text)

	// Удаляем все символы, кроме разрешенных
	cleanedText := reg.ReplaceAllString(lowerText, "")

	// Заменяем множественные пробелы на одинарные
	cleanedText = spaceReg.ReplaceAllString(cleanedText, " ")

	// Удаляем начальные и конечные пробелы
	cleanedText = strings.TrimSpace(cleanedText)

	// Разбиваем на слова (пустые строки игнорируются)
	words := strings.Fields(cleanedText)

	return words
}
