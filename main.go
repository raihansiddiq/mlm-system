package main

import (
	"fmt"
	"log"
	"mlm-system/service"
	"mlm-system/web"
	"net/http"
)

func main() {
	service.InitDB()

	http.HandleFunc("/view", web.TreeHTMLHandler)
	http.HandleFunc("/add-member", web.AddMemberHandler)
	http.HandleFunc("/migrate-member", web.MigrateMemberHandler)
	http.HandleFunc("/calculate-bonus", web.CalculateBonusHandler)

	fmt.Println("🚀 Server berjalan di http://localhost:8080/view")
	log.Fatal(http.ListenAndServe(":8080", nil))
}
