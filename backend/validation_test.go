package main

import (
	"encoding/json"
	"testing"
)

func TestDeviceName(t *testing.T) {
	cases := map[string]string{
		"Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/120.0 Safari/537.36":                       "Chrome, macOS",
		"Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/17.0 Safari/605.1.15":                   "Safari, macOS",
		"Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/120.0 Safari/537.36 Edg/120.0":                   "Edge, Windows",
		"Mozilla/5.0 (iPhone; CPU iPhone OS 17_0 like Mac OS X) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/17.0 Mobile/15E148 Safari/604.1": "Safari, iOS",
		"Mozilla/5.0 (X11; Linux x86_64; rv:120.0) Gecko/20100101 Firefox/120.0":                                                                  "Firefox, Linux",
		"PostmanRuntime/7.36": "Неизвестное устройство",
		"":                    "Неизвестное устройство",
	}
	for ua, want := range cases {
		if got := deviceName(ua); got != want {
			t.Errorf("%q: got %q want %q", ua, got, want)
		}
	}
}

func TestValidateContent(t *testing.T) {
	ok := []string{
		`{}`,
		`{"ru":{}}`,
		`{"ru":{"hero":{"title":"Привет","n":12345678901234567890},"seo":{"title":"T","description":"D"}},"zh":{"about":{}}}`,
	}
	for _, s := range ok {
		if f := validateContent(json.RawMessage(s)); len(f) != 0 {
			t.Errorf("%s: unexpected errors %v", s, f)
		}
	}
	bad := map[string]string{
		``:                           "content",
		`null`:                       "content",
		`[]`:                         "content",
		`"x"`:                        "content",
		`{"de":{}}`:                  "content.de",
		`{"ru":[]}`:                  "content.ru",
		`{"ru":null}`:                "content.ru",
		`{"ru":{"footer":{}}}`:       "content.ru.footer",
		`{"ru":{"seo":{"title":5}}}`: "content.ru.seo.title",
		`{"ru":{"seo":[]}}`:          "content.ru.seo",
	}
	for s, key := range bad {
		f := validateContent(json.RawMessage(s))
		if _, has := f[key]; !has {
			t.Errorf("%q: want error at %s, got %v", s, key, f)
		}
	}
	long := make([]byte, 0)
	for i := 0; i < 201; i++ {
		long = append(long, 'a')
	}
	f := validateContent(json.RawMessage(`{"ru":{"seo":{"title":"` + string(long) + `"}}}`))
	if f["content.ru.seo.title"] != "too_long" {
		t.Errorf("long title: %v", f)
	}
}

func TestProfileValidate(t *testing.T) {
	good := profileInput{FirstName: "Мирас", Email: " Admin@Forma.KZ ", Phone: "+7 701 123 45 67",
		TimeZone: "Asia/Almaty", Notifications: &Notifications{Orders: true}}
	p, f := good.validate()
	if len(f) != 0 || p.Email != "admin@forma.kz" || !p.Notifications.Orders {
		t.Fatalf("good: %v %+v", f, p)
	}
	cases := map[string]profileInput{
		"email":         {Email: "nope", TimeZone: "Asia/Almaty", Notifications: &Notifications{}},
		"phone":         {Email: "a@b.kz", Phone: "8701", TimeZone: "Asia/Almaty", Notifications: &Notifications{}},
		"time_zone":     {Email: "a@b.kz", TimeZone: "Mars/Base", Notifications: &Notifications{}},
		"notifications": {Email: "a@b.kz", TimeZone: "UTC"},
	}
	for key, in := range cases {
		if _, f := in.validate(); f[key] == "" {
			t.Errorf("%s: no error, got %v", key, f)
		}
	}
	_, f = profileInput{TimeZone: "UTC", Notifications: &Notifications{}}.validate()
	if f["email"] != "required" {
		t.Errorf("empty email: %v", f)
	}
}
