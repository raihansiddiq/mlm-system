package web

import (
	"html/template"
	"log"
	"mlm-system/service"
	"net/http"
)

type BonusItem struct {
	ID    string
	Bonus float64
}

type PageData struct {
	Roots       []*service.MemberWrapper
	BonusList   []BonusItem
	BonusID     string
	BonusResult float64
	AllMembers  []string
}

func renderTemplate(w http.ResponseWriter, data PageData) {
	tmpl, err := template.ParseFiles("web/template.html")
	if err != nil {
		log.Println("Error parsing template:", err)
		http.Error(w, "Internal Server Error", http.StatusInternalServerError)
		return
	}
	if err := tmpl.Execute(w, data); err != nil {
		log.Println("Error executing template:", err)
		http.Error(w, "Internal Server Error", http.StatusInternalServerError)
	}
}

func TreeHTMLHandler(w http.ResponseWriter, r *http.Request) {
	roots, allMembers, err := service.WrapMemberTree()
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	var bonusList []BonusItem
	for _, m := range allMembers {
		b, _ := service.CalculateBonus(m)
		bonusList = append(bonusList, BonusItem{ID: m, Bonus: b})
	}

	data := PageData{
		Roots:      roots,
		BonusList:  bonusList,
		AllMembers: allMembers,
	}
	renderTemplate(w, data)
}

func AddMemberHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Invalid request method", http.StatusMethodNotAllowed)
		return
	}

	id := r.FormValue("id")
	parentID := r.FormValue("parent_id")

	if err := service.RegisterMember(id, parentID); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	http.Redirect(w, r, "/view", http.StatusSeeOther)
}

func MigrateMemberHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Invalid request method", http.StatusMethodNotAllowed)
		return
	}

	id := r.FormValue("id")
	newParentID := r.FormValue("new_parent_id")

	if err := service.MigrateMember(id, newParentID); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	http.Redirect(w, r, "/view", http.StatusSeeOther)
}

func CalculateBonusHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Invalid request method", http.StatusMethodNotAllowed)
		return
	}

	id := r.FormValue("id")
	bonus, err := service.CalculateBonus(id)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	roots, allMembers, err := service.WrapMemberTree()
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	var bonusList []BonusItem
	for _, m := range allMembers {
		b, _ := service.CalculateBonus(m)
		bonusList = append(bonusList, BonusItem{ID: m, Bonus: b})
	}

	data := PageData{
		Roots:       roots,
		BonusList:   bonusList,
		BonusID:     id,
		BonusResult: bonus,
		AllMembers:  allMembers,
	}
	renderTemplate(w, data)
}
