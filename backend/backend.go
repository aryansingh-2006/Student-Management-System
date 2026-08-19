package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"slices"
	"strconv"
	"strings"
)

type Student struct {
	ID      int    `json:"id"`
	Name    string `json:"name"`
	Class   int    `json:"class"`
	Section string `json:"section"`
	RollNo  int    `json:"roll_no"`
}

var sections = []string{"A", "B", "C", "D"}

var currentID = 3

var students = []Student{
	{
		ID:      1,
		Name:    "John Doe",
		Class:   10,
		Section: "A",
		RollNo:  1,
	},
	{
		ID:      2,
		Name:    "Vedant Kumar",
		Class:   12,
		Section: "A",
		RollNo:  2,
	},
}

func writeJSON(w http.ResponseWriter, status int, data any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(data)
}

func rootHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeJSON(w, http.StatusMethodNotAllowed, map[string]any{
			"ok":    false,
			"error": "only GET method is allowed",
		})
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"ok":      true,
		"message": "server is running",
	})
	defer r.Body.Close()
}

func studentsHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeJSON(w, http.StatusMethodNotAllowed, map[string]any{
			"ok":    false,
			"error": "only GET method is allowed",
		})
		return
	}

	writeJSON(w, http.StatusOK, students)

	defer r.Body.Close()
}

func addStudentHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeJSON(w, http.StatusMethodNotAllowed, map[string]any{
			"ok":    false,
			"error": "only POST method is allowed",
		})
		return
	}

	defer r.Body.Close()

	var student Student

	dec := json.NewDecoder(r.Body)

	if err := dec.Decode(&student); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]any{
			"ok":    false,
			"error": "invalid json format",
		})
		return
	}

	student.Name = strings.TrimSpace(student.Name)

	if student.Name == "" {
		writeJSON(w, http.StatusBadRequest, map[string]any{
			"ok":    false,
			"error": "name must not be empty",
		})
		return
	}

	if student.Class <= 0 || student.Class > 12 {
		writeJSON(w, http.StatusBadRequest, map[string]any{
			"ok":    false,
			"error": "invalid class, must be between 1 and 12",
		})
		return
	}

	student.Section = strings.ToUpper(student.Section)

	if !slices.Contains(sections, student.Section) {
		writeJSON(w, http.StatusBadRequest, map[string]any{
			"ok":    false,
			"error": "invalid section, must be between A to D",
		})
		return
	}

	if (student.RollNo <= 0 || student.RollNo > 30) == true {
		writeJSON(w, http.StatusBadRequest, map[string]any{
			"ok":    false,
			"error": "invalid roll no, must be between 1 and 30",
		})
		return
	}

	student.ID = currentID
	currentID++

	writeJSON(w, http.StatusOK, map[string]any{
		"ok":      true,
		"message": "student is successfully added in slice",
		"data":    student,
	})

	students = append(students, student)
}

func removeStudentHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodDelete {
		writeJSON(w, http.StatusMethodNotAllowed, map[string]any{
			"ok":    false,
			"error": "only DELETE method is allowed",
		})
		return
	}

	defer r.Body.Close()

	string_ID := r.URL.Query().Get("id")
	ID, err := strconv.Atoi(string_ID)

	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]any{
			"ok":    false,
			"error": "invalid student id",
		})
		return
	}

	for i, student := range students {
		if student.ID == ID {
			students = append(students[:i], students[i+1:]...)

			writeJSON(w, http.StatusOK, map[string]any{
				"ok":      true,
				"message": "student deleted successfully",
				"data":    student,
			})
			return
		}
	}

	writeJSON(w, http.StatusNotFound, map[string]any{
		"ok":    false,
		"error": "student not found",
	})
}

func getStudentByIDHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeJSON(w, http.StatusMethodNotAllowed, map[string]any{
			"ok":    false,
			"error": "only GET method is allowed",
		})
		return
	}

	defer r.Body.Close()

	string_ID := r.URL.Query().Get("id")
	ID, err := strconv.Atoi(string_ID)

	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]any{
			"ok":    false,
			"error": "invalid student id",
		})
		return
	}

	for _, student := range students {
		if student.ID == ID {
			writeJSON(w, http.StatusOK, map[string]any{
				"ok":      true,
				"message": "student found in slice",
				"data":    student,
			})
			return
		}
	}

	writeJSON(w, http.StatusNotFound, map[string]any{
		"ok":    false,
		"error": "student not found in slice",
	})
}

func editStudentDetailsHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPatch {
		writeJSON(w, http.StatusMethodNotAllowed, map[string]any{
			"ok":    false,
			"error": "only PATCH method is allowed",
		})
		return
	}

	defer r.Body.Close()

	var student Student

	dec := json.NewDecoder(r.Body)

	if err := dec.Decode(&student); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]any{
			"ok":    false,
			"error": "invalid json format",
		})
		return
	}

	if student.ID == 0 {
		writeJSON(w, http.StatusBadRequest, map[string]any{
			"ok":    false,
			"error": "invalid student ID",
		})
		return
	}

	for i, stud := range students {
		if stud.ID == student.ID {
			if student.Name != "" {
				stud.Name = student.Name
			}

			if student.Class != 0 {
				stud.Class = student.Class
			}

			if student.Section != "" {
				stud.Section = student.Section
			}

			if student.RollNo != 0 {
				stud.RollNo = student.RollNo
			}

			students[i] = stud

			writeJSON(w, http.StatusOK, map[string]any{
				"ok":      true,
				"message": "student details updated successfully in slice",
				"data":    stud,
			})
			return
		}
	}

	writeJSON(w, http.StatusNotFound, map[string]any{
		"ok":    false,
		"error": "student not found in slice",
	})
}

func main() {
	// routes
	// get student routes
	http.HandleFunc("/", rootHandler)
	http.HandleFunc("/students", studentsHandler)
	http.HandleFunc("/add-student", addStudentHandler)
	http.HandleFunc("/remove-student", removeStudentHandler)
	http.HandleFunc("/student", getStudentByIDHandler)
	http.HandleFunc("/edit-student", editStudentDetailsHandler)

	// server running
	fmt.Println("server running at port:8000")
	err := http.ListenAndServe(":8000", nil)
	fmt.Println("Error: ", err)
}
