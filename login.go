package models

type Login struct {
	Correo  string `json:"correo"`
	Password string `json:"password"`
}