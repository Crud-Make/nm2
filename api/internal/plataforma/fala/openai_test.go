package fala

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
)

type chaveFixa string

func (c chaveFixa) Chave(context.Context) string { return string(c) }
func (chaveFixa) Resultado(int)                  {}

func TestFalar(t *testing.T) {
	var corpo map[string]string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/v1/audio/speech" || r.Header.Get("Authorization") != "Bearer k" {
			w.WriteHeader(http.StatusUnauthorized)
			return
		}
		_ = json.NewDecoder(r.Body).Decode(&corpo)
		_, _ = w.Write([]byte("mp3"))
	}))
	defer srv.Close()
	o := &OpenAI{chave: chaveFixa("k"), cliente: srv.Client(), url: srv.URL}
	audio, custo, err := o.Falar(context.Background(), "oxe")
	if err != nil || string(audio) != "mp3" || custo <= 0 {
		t.Fatalf("Falar = %q %v %v", audio, custo, err)
	}
	if corpo["model"] != Modelo || corpo["instructions"] == "" || corpo["input"] != "oxe" {
		t.Errorf("corpo = %v", corpo)
	}
	o.chave = chaveFixa("errada")
	if _, _, err := o.Falar(context.Background(), "x"); !errors.Is(err, ErrSemChave) {
		t.Errorf("chave errada = %v", err)
	}
	o.chave = chaveFixa("")
	if _, _, err := o.Falar(context.Background(), "x"); !errors.Is(err, ErrSemChave) {
		t.Errorf("sem chave = %v", err)
	}
}
