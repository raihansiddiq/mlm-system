package service

import (
	"fmt"
)

type Member struct {
	ID     string
	Parent *Member
}

type MemberWrapper struct {
	ID       string
	Parent   *MemberWrapper
	Children []*MemberWrapper
}

func RegisterMember(id, parentID string) error {
	if parentID != "" {
		var exists bool
		err := DB.QueryRow("SELECT EXISTS(SELECT 1 FROM members WHERE id=?)", parentID).Scan(&exists)
		if err != nil {
			return err
		}
		if !exists {
			return fmt.Errorf("parent not found")
		}
	}

	_, err := DB.Exec("INSERT INTO members (id, parent_id) VALUES (?, ?)", id, parentID)
	return err
}

func MigrateMember(id, newParentID string) error {
	var exists bool
	err := DB.QueryRow("SELECT EXISTS(SELECT 1 FROM members WHERE id=?)", id).Scan(&exists)
	if err != nil || !exists {
		return fmt.Errorf("member not found")
	}

	if newParentID != "" {
		err = DB.QueryRow("SELECT EXISTS(SELECT 1 FROM members WHERE id=?)", newParentID).Scan(&exists)
		if err != nil || !exists {
			return fmt.Errorf("new parent not found")
		}
	}

	_, err = DB.Exec("UPDATE members SET parent_id=? WHERE id=?", newParentID, id)
	return err
}

func GetChildren(parentID string) ([]string, error) {
	rows, err := DB.Query("SELECT id FROM members WHERE parent_id=?", parentID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var children []string
	for rows.Next() {
		var id string
		rows.Scan(&id)
		children = append(children, id)
	}
	return children, nil
}

func CalculateBonus(id string) (float64, error) {
	var total float64
	visited := make(map[string]bool) // track ID yang sudah dikunjungi

	var dfs func(string, int) error
	dfs = func(memberID string, level int) error {
		// Cegah infinite loop
		if visited[memberID] {
			return fmt.Errorf("cycle detected at member %s", memberID)
		}
		visited[memberID] = true

		children, err := GetChildren(memberID)
		if err != nil {
			return err
		}

		for _, c := range children {
			switch level {
			case 1:
				total += 1.0
			case 2:
				total += 0.5
			}
			if err := dfs(c, level+1); err != nil {
				return err
			}
		}
		return nil
	}

	return total, dfs(id, 1)
}

func WrapMemberTree() ([]*MemberWrapper, []string, error) {
	rows, err := DB.Query("SELECT id, parent_id FROM members")
	if err != nil {
		return nil, nil, err
	}
	defer rows.Close()

	memberMap := make(map[string]*MemberWrapper)
	parentMap := make(map[string]string)
	var allMembers []string

	for rows.Next() {
		var id string
		var parentID *string
		if err := rows.Scan(&id, &parentID); err != nil {
			return nil, nil, err
		}
		allMembers = append(allMembers, id)
		memberMap[id] = &MemberWrapper{ID: id}
		if parentID != nil {
			parentMap[id] = *parentID
		}
	}

	// Deteksi loop saat membangun tree
	for id, parentID := range parentMap {
		if id == parentID {
			return nil, nil, fmt.Errorf("invalid data: member %s is parent of itself", id)
		}
		if p, ok := memberMap[parentID]; ok {
			p.Children = append(p.Children, memberMap[id])
			memberMap[id].Parent = p
		}
	}

	var roots []*MemberWrapper
	for _, m := range memberMap {
		if m.Parent == nil {
			roots = append(roots, m)
		}
	}

	return roots, allMembers, nil
}
