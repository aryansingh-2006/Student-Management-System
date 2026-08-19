package main

import (
	"bufio"
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"strconv"
	"strings"
)

var backendURL = "http://localhost:8000"

type Student struct {
	ID      int    `json:"id"`
	Name    string `json:"name"`
	Class   int    `json:"class"`
	Section string `json:"section"`
	RollNo  int    `json:"roll_no"`
}

type StudentResponse struct {
	Data    Student `json:"data"`
	Message string  `json:"message"`
	OK      bool    `json:"ok"`
}

func fetchStudentsRecord() ([]Student, error) {
	url := backendURL + "/students"
	resp, err := http.Get(url)
	if err != nil {
		return []Student{}, err
	}

	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return []Student{}, fmt.Errorf("failed to fetch /students endpoint")
	}

	// bodyBytes, err := io.ReadAll(resp.Body)

	var students []Student

	if err := json.NewDecoder(resp.Body).Decode(&students); err != nil {
		return []Student{}, err
	}

	// fmt.Println("Response Body: ", resp.Body)
	// fmt.Println("Student: ", students)

	return students, nil
}

func fetchSingleStudentRecord(ID int) (Student, error) {
	url := backendURL + "/student" + "?id=" + strconv.Itoa(ID)

	resp, err := http.Get(url)
	if err != nil {
		return Student{}, err
	}

	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return Student{}, fmt.Errorf("failed to fetch /student endpoint")
	}

	var studentResponse StudentResponse
	if err := json.NewDecoder(resp.Body).Decode(&studentResponse); err != nil {
		return Student{}, err
	}

	return studentResponse.Data, nil
}

func addStudentRecord(student Student) error {
	url := backendURL + "/add-student"
	jsonData, err := json.Marshal(student)
	if err != nil {
		return err
	}
	resp, err := http.Post(url, "application/json", bytes.NewBuffer(jsonData))
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("failed to add student record")
	}
	return nil
}

func removeStudentRecord(ID int) error {
	url := backendURL + "/remove-student?id=" + strconv.Itoa(ID)

	req, err := http.NewRequest(http.MethodDelete, url, nil)
	if err != nil {
		return err
	}

	client := &http.Client{}

	resp, err := client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("failed to remove student data: %s", resp.Status)
	}

	return nil
}

func updateStudentRecord(student Student) error {
	url := backendURL + "/edit-student"
	jsonData, err := json.Marshal(student)

	if err != nil {
		return err
	}

	req, err := http.NewRequest(http.MethodPatch, url, bytes.NewBuffer(jsonData))
	if err != nil {
		return err
	}

	req.Header.Set("Content-Type", "application/json")

	client := &http.Client{}

	resp, err := client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("failed to update student data: %s", resp.Status)
	}

	return nil

}

func main() {

	reader := bufio.NewReader(os.Stdin)
	scanner := bufio.NewScanner(os.Stdin)
	var opr int

	// var name string
	// fmt.Print("Enter your name: ")
	// name, _ = reader.ReadString('\n')
	// fmt.Fscan(reader, &name)
	// fmt.Print("Name: ", name)

	var exit = false

	for !exit {
		fmt.Println("What operation do you want to perform:")
		fmt.Println("[1] Get all students data")
		fmt.Println("[2] Get single student data")
		fmt.Println("[3] Add student data")
		fmt.Println("[4] Remove student data")
		fmt.Println("[5] Update student data")
		fmt.Println("[0] Exit")
		fmt.Print("input: ")
		fmt.Fscan(reader, &opr)
		fmt.Println()

		switch opr {
		case 0:
			exit = true
			fmt.Println("Program ended successfully")
		case 1:
			resp, err := fetchStudentsRecord()
			if err != nil {
				fmt.Println("Error: ", err)
				continue
			}

			for _, student := range resp {
				fmt.Println("ID:", student.ID, "\n", "Name:", student.Name, "\n", "Class:", student.Class, "\n", "Section:", student.Section, "\n", "Roll No:", student.RollNo)
				fmt.Println()
			}
		case 2:
			var ID int
			fmt.Print("Enter student id: ")
			fmt.Fscan(reader, &ID)
			student, err := fetchSingleStudentRecord(ID)
			if err != nil {
				fmt.Println("Error: ", err)
				continue
			}

			fmt.Println("ID:", student.ID, "\n", "Name:", student.Name, "\n", "Class:", student.Class, "\n", "Section:", student.Section, "\n", "Roll No:", student.RollNo)
			fmt.Println()
		case 3:
			var student Student
			fmt.Print("Enter student name: ")

			// Read the entire line until a newline character is encountered
			if scanner.Scan() {
				fullName := scanner.Text()
				student.Name = strings.TrimSpace(fullName)
			}

			// Check for any errors that might have occurred during scanning
			if err := scanner.Err(); err != nil {
				fmt.Println("Error reading input:", err)
			}

			fmt.Print("Enter student class: ")
			fmt.Fscan(reader, &student.Class)
			fmt.Print("Enter student section: ")
			fmt.Fscan(reader, &student.Section)
			fmt.Print("Enter student roll no: ")
			fmt.Fscan(reader, &student.RollNo)

			err := addStudentRecord(student)
			if err != nil {
				fmt.Println("Error: ", err)
				continue
			}
			fmt.Println("Student record added successfully")
			fmt.Println()

		case 4:
			var ID int
			fmt.Print("Enter student id: ")
			fmt.Fscan(reader, &ID)
			err := removeStudentRecord(ID)
			if err != nil {
				fmt.Println("Error: ", err)
				continue
			}

			fmt.Println("student data removed successfully")
			fmt.Println()
		case 5:
			var student Student
			fmt.Print("Enter student id: ")
			fmt.Fscan(reader, &student.ID)
			fmt.Print("Enter student name: ")

			// Read the entire line until a newline character is encountered
			if scanner.Scan() {
				fullName := scanner.Text()
				student.Name = strings.TrimSpace(fullName)
			}

			// Check for any errors that might have occurred during scanning
			if err := scanner.Err(); err != nil {
				fmt.Println("Error reading input:", err)
			}

			fmt.Print("Enter student class: ")
			fmt.Fscan(reader, &student.Class)
			fmt.Print("Enter student section: ")
			fmt.Fscan(reader, &student.Section)
			fmt.Print("Enter student roll no: ")
			fmt.Fscan(reader, &student.RollNo)

			err := updateStudentRecord(student)
			if err != nil {
				fmt.Println("Error: ", err)
				continue
			}
			fmt.Println("Student record updated successfully")
			fmt.Println()
		}
	}
}
