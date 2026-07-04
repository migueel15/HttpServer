package main

import (
	"encoding/json"
	"fmt"
	"http-server/src/pkg/httpx"
	"strconv"
)

type UserExample struct {
	Name string `json:"name"`
	Age  int    `json:"age"`
}

func main() {

	router := httpx.NewRouter()

	router.HandleFunc("GET", "/users", func(w httpx.ResponseWriter, r *httpx.Request) {
		w.Write([]byte("Esta es la lista de usuarios"))
	})

	router.HandleFunc("POST", "/users", func(w httpx.ResponseWriter, r *httpx.Request) {
		var user UserExample
		json.NewDecoder(r.Body).Decode(&user)

		w.Write([]byte("La peticion de creacion de usuario mando esta informacion: " + user.Name + ":" + strconv.Itoa(user.Age)))
	})

	server := httpx.NewServer("127.0.0.1:3000", router)
	err := server.ListenAndServe()
	if err != nil {
		fmt.Println(err)
	}
}
