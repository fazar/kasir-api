package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"
	"strings"
)

type Produk struct {
	ID int `json:"id"`
	Nama string `json:"nama"`
	Harga int `json:"harga"`
	Stok int `json:"stok"`
}

var produk = []Produk{
	{ID: 1, Nama: "Indomie", Harga: 3500, Stok: 10},
	{ID: 2, Nama: "Nasgor", Harga: 5000, Stok: 5},
}

func main(){
	http.HandleFunc("/api/produk/", func(w http.ResponseWriter, r *http.Request){
		switch r.Method {
		case "GET":
			getProdukById(w, r)
		case "PUT":
			updateProduk(w, r)
		case "DELETE":
			deleteProduk(w, r)
		}
	
	})

	http.HandleFunc("/api/produk", func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
			case "GET":
				w.Header().Set("Content-type", "application/json")
				json.NewEncoder(w).Encode(produk)
			case "POST":
				var produkBaru Produk 
				err := json.NewDecoder(r.Body).Decode(&produkBaru)
				if err != nil {
					http.Error(w, "invalid request", http.StatusBadRequest)
					return
				}

				produkBaru.ID = len(produk) + 1
				produk = append(produk, produkBaru)

				w.Header().Set("Content-type", "application/json")
				w.WriteHeader(http.StatusCreated)
				json.NewEncoder(w).Encode(produkBaru)
		}
	})

	http.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-type", "application/json")
		json.NewEncoder(w).Encode(map[string]string{
			"status": "OK",
			"message": "API Running",
		})
	})
	err := http.ListenAndServe(":8080", nil)
	if err != nil {
		fmt.Println("Gagal Running")
	}

	fmt.Println("Server running on localhost:8080")
}

func deleteProduk(w http.ResponseWriter, r *http.Request) {
	idStr := strings.TrimPrefix(r.URL.Path, "/api/produk/")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		http.Error(w, "Invalid Produk Id", http.StatusBadRequest)
		return
	}


	for i, p := range produk {
		if p.ID == id {
			produk = append(produk[:1], produk[i+1:]...)
			w.Header().Set("Content-type", "application/json")
			json.NewEncoder(w).Encode(map[string]string{
				"message": "sukses delete",
			})

			return
		}
	}
}

func updateProduk(w http.ResponseWriter, r *http.Request) {
	idStr := strings.TrimPrefix(r.URL.Path, "/api/produk/")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		http.Error(w, "Invalid Produk Id", http.StatusBadRequest)
		return
	}

	

	var updateProduk Produk
	err = json.NewDecoder(r.Body).Decode(&updateProduk)

	for i := range produk {
		if produk[i].ID == id {
			updateProduk.ID = id
			produk[i] = updateProduk
			w.Header().Set("Content-type", "application/json")
			json.NewEncoder(w).Encode(updateProduk)
		}
	}
	
}

func getProdukById(w http.ResponseWriter, r *http.Request) {
	idStr := strings.TrimPrefix(r.URL.Path, "/api/produk/")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		http.Error(w, "Invalid Produk Id", http.StatusBadRequest)
		return
	}

	for _, p := range produk {
		if p.ID == id {
			w.Header().Set("Content-type", "application/json")
			json.NewEncoder(w).Encode(p)
			return
		}
	}

	http.Error(w, "Produk belum ada", http.StatusNotFound)
}