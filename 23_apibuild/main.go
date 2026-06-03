package main

import (
	"encoding/json"
	"fmt"
	"io"
	"log"
	"math/rand"
	"net/http"
	"strconv"
	"time"

	"github.com/gorilla/mux"
)

// model for courses - file
type Course struct {
	CourseId    string  `json:"courseid"`
	CourseName  string  `json:"coursename"`
	CoursePrice int     `json:"price"`
	Author      *Author `json:"author"`
}
type Author struct {
	Fullname string `json:"fullname"`
	Website  string `json:"website"`
}

// fake DB
var courses []Course

// middleware
func (c *Course) IsEmpty() bool {
	return c.CourseName == ""
}
func main() {
	fmt.Println("API learn is online")
	//seeding some data
	courses = append(courses, Course{CourseId: "2", CourseName: "ReactJs",
		CoursePrice: 300, Author: &Author{Fullname: "Arnab", Website: "arnab-pachal-vercel.app"}})
	courses = append(courses, Course{CourseId: "3", CourseName: "WebDev In NextJs",
		CoursePrice: 400, Author: &Author{Fullname: "Arnab", Website: "arnab-pachal-vercel.app"}})

	//listen to a port

	r := mux.NewRouter()

	r.HandleFunc("/", serveHome).Methods("GET")
	r.HandleFunc("/getAllCourses", getAllCourses).Methods("GET")
	r.HandleFunc("/getOneCourse/{id}", getOneCourse).Methods("GET")
	r.HandleFunc("/createOneCourse", createOneCourse).Methods("POST")
	r.HandleFunc("/updateOneCourse/{id}", updateOneCourse).Methods("PUT")
	r.HandleFunc("/deleteOneCourse/{id}", deleteOneCourse).Methods("DELETE")
	r.HandleFunc("/deleteAllCourses", deleteAllCourses).Methods("DELETE")
	log.Fatal(http.ListenAndServe(":4000", r))
}

//controllers - file

//serve home route

func serveHome(w http.ResponseWriter, r *http.Request) {
	w.Write([]byte("<h1>Welcome to the API of Golang </h1>"))
}

func getAllCourses(w http.ResponseWriter, r *http.Request) {
	fmt.Println("Get all courses")
	w.Header().Set("content-Type", "application/json")
	json.NewEncoder(w).Encode(courses)
}

func getOneCourse(w http.ResponseWriter, r *http.Request) {
	fmt.Println("get one course")
	w.Header().Set("content-Type", "application/json")

	params := mux.Vars(r)

	//loop through courses , find mathcing id amd return response
	for _, course := range courses {
		if course.CourseId == params["id"] {
			json.NewEncoder(w).Encode(course)
			return
		}
	}
	json.NewEncoder(w).Encode("No course found with given id")
	return
}

func createOneCourse(w http.ResponseWriter, r *http.Request) {
	fmt.Println("Create one course")
	w.Header().Set("Content-Type", "application/json")

	if r.Body == nil {
		http.Error(w, "Please send some data", http.StatusBadRequest)
		return
	}

	bodyBytes, err := io.ReadAll(r.Body)
	if err != nil {
		http.Error(w, "Unable to read body", http.StatusBadRequest)
		return
	}

	if !json.Valid(bodyBytes) {
		http.Error(w, "Invalid JSON format", http.StatusBadRequest)
		return
	}

	var course Course
	err = json.Unmarshal(bodyBytes, &course)
	if err != nil {
		http.Error(w, "Unable to decode JSON", http.StatusBadRequest)
		return
	}

	if course.IsEmpty() {
		http.Error(w, "No data inside JSON", http.StatusBadRequest)
		return
	}

	rand.Seed(time.Now().UnixNano())
	course.CourseId = strconv.Itoa(rand.Intn(100))
	courses = append(courses, course)

	json.NewEncoder(w).Encode(course)
}
func updateOneCourse(w http.ResponseWriter, r *http.Request) {
	fmt.Println("update one course")
	w.Header().Set("content-Type", "application/json")
	params := mux.Vars(r)
	//loop , id  , remove add with my Id
	for index, course := range courses {
		if course.CourseId == params["id"] {
			courses = append(courses[:index], courses[index+1:]...)
			var course Course
			_ = json.NewDecoder(r.Body).Decode(&course)
			course.CourseId = params["id"]
			courses = append(courses, course)
			json.NewEncoder(w).Encode(course)
			return
		}
	}
	json.NewEncoder(w).Encode("Id is Not found")
	return
}

func deleteOneCourse(w http.ResponseWriter, r *http.Request) {
	fmt.Println("delete one course")
	w.Header().Set("content-Type", "application/json")
	params := mux.Vars(r)
	//loop , id  , remove add with my Id
	for index, course := range courses {
		if course.CourseId == params["id"] {
			courses = append(courses[:index], courses[index+1:]...)
			json.NewEncoder(w).Encode(course)
			return
		}
	}
	json.NewEncoder(w).Encode("Id is Not found")
	return
}

func deleteAllCourses(w http.ResponseWriter, r *http.Request) {
	fmt.Println("delete delete course")
	w.Header().Set("content-Type", "application/json")

	//loop , id  , remove add with my Id
	courses = []Course{}
	json.NewEncoder(w).Encode(courses)
	return
}
