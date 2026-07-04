package main

import (
    "fmt"
    "net/http"
)

func getHealthz(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("X-Instance-Id", "1");
}

func main() {
	mux := http.NewServeMux();
 	mux.HandleFunc("/healthz", getHealthz)

  err := http.ListenAndServe(":3333", mux)
	if err != nil {
		fmt.Println(err.Error());
	}

}
