package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
)

var (
	port string
)

func init() {
	flag.StringVar(&port, "p", "8000", "listen port")
}

func main() {
	flag.Parse()

	http.HandleFunc("/", IndexView)
	http.HandleFunc("/event", GetEventHandler)

	fs := http.FileServer(http.Dir("static"))
	http.Handle("/static/", http.StripPrefix("/static/", fs))

	fmt.Printf("Listening on %s.\n", port)
	log.Fatal(http.ListenAndServe(":"+port, nil))
}

// IndexView render the index template
func IndexView(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("content-type", "text/html; charset=utf-8")
	f, err := os.Open("index.html")
	chk(err)
	defer f.Close()
	io.Copy(w, f)
}

// GetEventHandler return the latest event and attendance info as json
func GetEventHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("content-type", "application/json")
	writeErrAsJSON := func(w io.Writer, err error) {
		chk(
			json.NewEncoder(w).Encode(
				map[string]string{
					"message": err.Error(),
				},
			),
		)
	}

	// 테스트 데이터로 임시 대체
	testMembers := []MeetupMember{
		{
			Member: struct {
				ID    int    "json:\"id\""
				Name  string "json:\"name\""
				Photo struct {
					ID        int    "json:\"id\""
					PhotoLink string "json:\"photo_link\""
				} "json:\"photo\""
			}{
				ID:   1,
				Name: "홍길동",
			},
			Response: "yes",
		},
		{
			Member: struct {
				ID    int    "json:\"id\""
				Name  string "json:\"name\""
				Photo struct {
					ID        int    "json:\"id\""
					PhotoLink string "json:\"photo_link\""
				} "json:\"photo\""
			}{
				ID:   2,
				Name: "김철수",
			},
			Response: "yes",
		},
		{
			Member: struct {
				ID    int    "json:\"id\""
				Name  string "json:\"name\""
				Photo struct {
					ID        int    "json:\"id\""
					PhotoLink string "json:\"photo_link\""
				} "json:\"photo\""
			}{
				ID:   3,
				Name: "이영희",
			},
			Response: "yes",
		},
	}

	err := json.NewEncoder(w).Encode(testMembers)
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		writeErrAsJSON(w, err)
		return
	}

	// 원래 코드 (주석 처리)
	// members, err := MeetupResvMembersOfLastEvent()
	// if err != nil {
	// 	w.WriteHeader(http.StatusInternalServerError)
	// 	writeErrAsJSON(w, err)
	// 	return
	// }
	// err = json.NewEncoder(w).Encode(members)
	// if err != nil {
	// 	w.WriteHeader(http.StatusInternalServerError)
	// 	writeErrAsJSON(w, err)
	// 	return
	// }
}

func chk(err error) {
	if err != nil {
		panic(err)
	}
}
