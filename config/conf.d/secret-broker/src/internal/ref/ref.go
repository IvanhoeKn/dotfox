// Package ref разбирает ссылки на секреты: sb://<запись>/<поле> и строки env-файла ИМЯ=ссылка.
//
// sb:// — логическое имя из items.toml, не зависит от менеджера паролей. Куда оно указывает
// (bw://… или схема другого бэкенда), знает только items.toml.
package ref

import (
	"bufio"
	"fmt"
	"io"
	"net/url"
	"regexp"
	"strings"
)

// Ref — одна ссылка: запись и поле.
type Ref struct {
	Item  string
	Field string
}

func (r Ref) String() string { return "sb://" + r.Item + "/" + url.PathEscape(r.Field) }

var (
	itemRe  = regexp.MustCompile(`^[a-z0-9][a-z0-9._-]{0,63}$`)
	envRe   = regexp.MustCompile(`^[A-Za-z_][A-Za-z0-9_]*$`)
	fieldRe = regexp.MustCompile(`^(username|password|totp|notes|uri|fields\.[^/\x00-\x1f]{1,128})$`)
)

// Parse разбирает "sb://item/field". Имя поля может быть экранировано как в URL
// (fields.API%20key → поле «API key»).
func Parse(s string) (Ref, error) {
	rest, ok := strings.CutPrefix(s, "sb://")
	if !ok {
		return Ref{}, fmt.Errorf("ссылка %q: нужен префикс sb://", s)
	}
	item, field, ok := strings.Cut(rest, "/")
	if !ok || field == "" {
		return Ref{}, fmt.Errorf("ссылка %q: нужен вид sb://<запись>/<поле>", s)
	}
	if !itemRe.MatchString(item) {
		return Ref{}, fmt.Errorf("ссылка %q: имя записи — строчные латинские буквы, цифры, . _ -", s)
	}
	f, err := url.PathUnescape(field)
	if err != nil {
		return Ref{}, fmt.Errorf("ссылка %q: поле: %v", s, err)
	}
	if !fieldRe.MatchString(f) {
		return Ref{}, fmt.Errorf("ссылка %q: поле — username, password, totp, notes, uri или fields.<имя>", s)
	}
	return Ref{Item: item, Field: f}, nil
}

// EnvPair — переменная окружения дочернего процесса и откуда взять её значение.
type EnvPair struct {
	Name string
	Ref  Ref
}

// ParseEnvPair разбирает "ИМЯ=sb://item/field" (аргумент --env).
func ParseEnvPair(s string) (EnvPair, error) {
	name, val, ok := strings.Cut(s, "=")
	if !ok {
		return EnvPair{}, fmt.Errorf("%q: нужен вид ИМЯ=sb://запись/поле", s)
	}
	if !envRe.MatchString(name) {
		return EnvPair{}, fmt.Errorf("%q: недопустимое имя переменной", name)
	}
	r, err := Parse(val)
	if err != nil {
		return EnvPair{}, err
	}
	return EnvPair{Name: name, Ref: r}, nil
}

// ParseEnvFile читает env-файл (формат config/refs/*.refs): ИМЯ=sb://…, # — комментарий.
// Ссылок мимо посредника (схем конкретных менеджеров) в refs нет: любая другая схема — ошибка.
func ParseEnvFile(r io.Reader) (pairs []EnvPair, err error) {
	sc := bufio.NewScanner(r)
	n := 0
	for sc.Scan() {
		n++
		line := strings.TrimSpace(sc.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		line = strings.TrimPrefix(line, "export ")
		name, val, ok := strings.Cut(line, "=")
		if ok {
			val = strings.Trim(strings.TrimSpace(val), `"'`)
			line = name + "=" + val
		}
		p, perr := ParseEnvPair(line)
		if perr != nil {
			return nil, fmt.Errorf("строка %d: %v", n, perr)
		}
		pairs = append(pairs, p)
	}
	return pairs, sc.Err()
}
