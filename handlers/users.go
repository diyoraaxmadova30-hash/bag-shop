package handlers

import (
	"database/sql"
	"encoding/json"
	"net/http"
	"shop/models"
)

// ══════════════════════════════════════
// USERS
// ══════════════════════════════════════

func (h *Handler) Users(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		h.getUsers(w, r)
	case http.MethodPost:
		h.createUser(w, r)
	default:
		fail(w, http.StatusMethodNotAllowed, "Method not allowed")
	}
}

func (h *Handler) UserByID(w http.ResponseWriter, r *http.Request) {
	id, err := pathID(r, "/api/users/")
	if err != nil {
		fail(w, http.StatusBadRequest, "Noto'g'ri ID")
		return
	}
	switch r.Method {
	case http.MethodGet:
		h.getUser(w, r, id)
	case http.MethodPut:
		h.updateUser(w, r, id)
	case http.MethodDelete:
		h.deleteUser(w, r, id)
	default:
		fail(w, http.StatusMethodNotAllowed, "Method not allowed")
	}
}

func (h *Handler) getUsers(w http.ResponseWriter, r *http.Request) {
	if h.demo {
		users := make([]models.User, 0, len(demoUsers))
		for _, u := range demoUsers {
			users = append(users, models.User{ID: u.ID, Name: u.Name, Email: u.Email})
		}
		ok(w, users)
		return
	}

	rows, err := h.db.Query("SELECT id, name, email FROM users ORDER BY id")
	if err != nil {
		fail(w, http.StatusInternalServerError, err.Error())
		return
	}
	defer rows.Close()

	users := []models.User{}
	for rows.Next() {
		var u models.User
		if err := rows.Scan(&u.ID, &u.Name, &u.Email); err != nil {
			fail(w, http.StatusInternalServerError, err.Error())
			return
		}
		users = append(users, u)
	}
	ok(w, users)
}

func (h *Handler) getUser(w http.ResponseWriter, r *http.Request, id int) {
	if h.demo {
		for _, u := range demoUsers {
			if u.ID == id {
				ok(w, models.User{ID: u.ID, Name: u.Name, Email: u.Email})
				return
			}
		}
		fail(w, http.StatusNotFound, "Foydalanuvchi topilmadi")
		return
	}

	var u models.User
	err := h.db.QueryRow(
		"SELECT id, name, email FROM users WHERE id=$1", id,
	).Scan(&u.ID, &u.Name, &u.Email)
	if err == sql.ErrNoRows {
		fail(w, http.StatusNotFound, "Foydalanuvchi topilmadi")
		return
	}
	if err != nil {
		fail(w, http.StatusInternalServerError, err.Error())
		return
	}
	ok(w, u)
}

func (h *Handler) createUser(w http.ResponseWriter, r *http.Request) {
	var req models.User
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		fail(w, http.StatusBadRequest, "JSON xato: "+err.Error())
		return
	}
	if req.Name == "" || req.Email == "" || req.Password == "" {
		fail(w, http.StatusBadRequest, "name, email va password majburiy")
		return
	}

	if h.demo {
		for _, u := range demoUsers {
			if u.Email == req.Email {
				fail(w, http.StatusConflict, "Bu email allaqachon ro'yxatdan o'tgan")
				return
			}
		}
		req.ID = demoNextUserID
		demoNextUserID++
		demoUsers = append(demoUsers, req)
		created(w, models.User{ID: req.ID, Name: req.Name, Email: req.Email})
		return
	}

	var existID int
	err := h.db.QueryRow("SELECT id FROM users WHERE email=$1", req.Email).Scan(&existID)
	if err == nil && existID > 0 {
		fail(w, http.StatusConflict, "Bu email allaqachon ro'yxatdan o'tgan")
		return
	}
	if err != nil && err != sql.ErrNoRows {
		fail(w, http.StatusInternalServerError, err.Error())
		return
	}

	var u models.User
	err = h.db.QueryRow(
		"INSERT INTO users(name, email, password) VALUES($1, $2, $3) RETURNING id, name, email",
		req.Name, req.Email, req.Password,
	).Scan(&u.ID, &u.Name, &u.Email)
	if err != nil {
		fail(w, http.StatusInternalServerError, err.Error())
		return
	}
	created(w, u)
}

func (h *Handler) updateUser(w http.ResponseWriter, r *http.Request, id int) {
	var req models.User
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		fail(w, http.StatusBadRequest, "JSON xato")
		return
	}
	if req.Name == "" || req.Email == "" {
		fail(w, http.StatusBadRequest, "name va email majburiy")
		return
	}

	if h.demo {
		targetIdx := -1
		for i, u := range demoUsers {
			if u.ID == id {
				targetIdx = i
			} else if u.Email == req.Email {
				fail(w, http.StatusConflict, "Bu email allaqachon band")
				return
			}
		}
		if targetIdx == -1 {
			fail(w, http.StatusNotFound, "Foydalanuvchi topilmadi")
			return
		}
		demoUsers[targetIdx].Name = req.Name
		demoUsers[targetIdx].Email = req.Email
		if req.Password != "" {
			demoUsers[targetIdx].Password = req.Password
		}
		ok(w, models.User{
			ID:    id,
			Name:  demoUsers[targetIdx].Name,
			Email: demoUsers[targetIdx].Email,
		})
		return
	}

	var existID int
	err := h.db.QueryRow("SELECT id FROM users WHERE email=$1 AND id<>$2", req.Email, id).Scan(&existID)
	if err == nil && existID > 0 {
		fail(w, http.StatusConflict, "Bu email allaqachon band")
		return
	}
	if err != nil && err != sql.ErrNoRows {
		fail(w, http.StatusInternalServerError, err.Error())
		return
	}

	var res sql.Result
	if req.Password != "" {
		res, err = h.db.Exec(
			"UPDATE users SET name=$1, email=$2, password=$3 WHERE id=$4",
			req.Name, req.Email, req.Password, id,
		)
	} else {
		res, err = h.db.Exec(
			"UPDATE users SET name=$1, email=$2 WHERE id=$3",
			req.Name, req.Email, id,
		)
	}
	if err != nil {
		fail(w, http.StatusInternalServerError, err.Error())
		return
	}
	if rows, err := res.RowsAffected(); err == nil && rows == 0 {
		fail(w, http.StatusNotFound, "Foydalanuvchi topilmadi")
		return
	}
	ok(w, models.User{ID: id, Name: req.Name, Email: req.Email})
}

func (h *Handler) deleteUser(w http.ResponseWriter, r *http.Request, id int) {
	if h.demo {
		for i, u := range demoUsers {
			if u.ID == id {
				demoUsers = append(demoUsers[:i], demoUsers[i+1:]...)
				ok(w, map[string]string{"message": "Foydalanuvchi o'chirildi"})
				return
			}
		}
		fail(w, http.StatusNotFound, "Foydalanuvchi topilmadi")
		return
	}

	res, err := h.db.Exec("DELETE FROM users WHERE id=$1", id)
	if err != nil {
		fail(w, http.StatusInternalServerError, err.Error())
		return
	}
	if rows, err := res.RowsAffected(); err == nil && rows == 0 {
		fail(w, http.StatusNotFound, "Foydalanuvchi topilmadi")
		return
	}
	ok(w, map[string]string{"message": "Foydalanuvchi o'chirildi"})
}
