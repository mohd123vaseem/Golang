package main

import (
	"encoding/json"
	"fmt"
	"log"
	"math/rand"
	"net/http"
	"strconv"
	"time"

	"github.com/gorilla/mux"
)

// Model - file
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

// Fake DB
var courses []Course //slice of type course.

// Middleware, helper - file
func (c *Course) IsEmpty() bool {
	return c.CourseId == "" && c.CourseName == ""
}

func main() {
	fmt.Println("API - LearnCodeOnline.in")
	r := mux.NewRouter()
	//mux.NewRouter() is a constructor function from the gorilla/mux package that creates and 
	//returns a brand-new, empty router instance (*mux.Router). It routes (dispatches) incoming HTTP requests 
	// to their matching handler functions based on the URL path and HTTP method.
	
	//seeding
	courses = append(courses, Course{CourseId: "2", CourseName: "ReactJS", CoursePrice: 299, Author: &Author{Fullname: "Mohd Vaseem", Website: "md.dev"}})
	courses = append(courses, Course{CourseId: "4", CourseName: "MERN Stack", CoursePrice: 199, Author: &Author{Fullname: "Md Vaz", Website: "go.dev"}})

	//routing
	r.HandleFunc("/", serveHome).Methods("GET")
	r.HandleFunc("/courses", getAllCourses).Methods("GET")
	r.HandleFunc("/course/{id}", getOneCourse).Methods("GET")
	r.HandleFunc("/course", createOneCourse).Methods("POST")
	r.HandleFunc("/course/{id}", updateOneCourse).Methods("PUT")
	r.HandleFunc("/course/{id}", deleteOneCourse).Methods("DELETE")

	/*

		r.HandleFunc(path, handler): Connects a URL path to a specific Go function (called a handler or controller).

		{id} (Path Variable): A dynamic placeholder. Instead of writing separate routes for /course/1, /course/2, and /course/3, 
		{id} captures whatever value is in that spot so getOneCourse can look it up.

		.Methods("..."): Restricts the route to a specific HTTP verb. Notice that /course/{id} appears three times in your code 
		because the HTTP method is different each time, the router knows which function to run
	*/

	// listen to a port
	log.Fatal(http.ListenAndServe(":4000", r))
	// server starts at port 4000 and hands all incoming traffic directly to your router r
}

//controller - file
// serve home route

func serveHome(w http.ResponseWriter, r *http.Request) {

	w.Write([]byte("<h1>Welcome to the Api Builder<h1/>"))
}

func getAllCourses(w http.ResponseWriter, r *http.Request) {

	fmt.Println("All courses data :")
	w.Header().Set("conent-type", "application/json")
	json.NewEncoder(w).Encode(courses)
}

func getOneCourse(w http.ResponseWriter, r *http.Request) {

	fmt.Println("One course is :")
	w.Header().Set("conent-type", "application/json")

	params := mux.Vars(r)

	for _, course := range courses {

		if course.CourseId == params["id"] {

			json.NewEncoder(w).Encode(course)
			return
		}
	}

	json.NewEncoder(w).Encode("No course is found for response provided id")
	// json.NewEncoder(w).Encode(fmt.Sprintf("No course is found for response id: %s", params["id"]))

}

func createOneCourse(w http.ResponseWriter, r *http.Request) {
	fmt.Println("Create one course")
	w.Header().Set("Content-Type", "application/json")

	// Empty request body check
	if r.Body == nil {
		json.NewEncoder(w).Encode("Please send some data")
		return
	}

	var course Course
	err := json.NewDecoder(r.Body).Decode(&course)

	if err != nil {
		json.NewEncoder(w).Encode("Invalid JSON body")
		return
	}

	// Check if course fields are empty using the helper method
	if course.IsEmpty() {
		json.NewEncoder(w).Encode("No data inside JSON")
		return
	}

	// Generate a unique ID and append to fake DB
	rand.Seed(time.Now().UnixNano()) //generates a unique starting point ,so it gives diff sequence of nums everytime.
	course.CourseId = strconv.Itoa(rand.Intn(100))
	courses = append(courses, course)

	json.NewEncoder(w).Encode(course)
	return
}

func updateOneCourse(w http.ResponseWriter, r *http.Request) { //UPDATE-Course
	fmt.Println("Update one course")
	w.Header().Set("Content-Type", "application/json")

	// 1. Grab course id from request params
	params := mux.Vars(r) // Reads URL path variables (like /course/{id}), not the request body

	id, ok := params["id"]

	if id == "" || ok == false {
		json.NewEncoder(w).Encode("please provide the new ID")
	}

	// 2. Loop through courses, remove matching id, and append updated course
	for index, course := range courses {
		if course.CourseId == params["id"] {
			courses = append(courses[:index], courses[index+1:]...)

			var updatedCourse Course
			_ = json.NewDecoder(r.Body).Decode(&updatedCourse)
			updatedCourse.CourseId = params["id"]
			courses = append(courses, updatedCourse)

			json.NewEncoder(w).Encode(updatedCourse)
			return
		}
	}

	// 3. Return message if no matching course was found
	json.NewEncoder(w).Encode("No course found with given id")
}

func deleteOneCourse(w http.ResponseWriter, r *http.Request) {
	fmt.Println("Please delete this course")
	w.Header().Set("Content-Type", "application/json")

	// Reads URL path variables (like /course/{id}), not the request body
	params := mux.Vars(r)
	id, ok := params["id"]
	if !ok || id == "" {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode("Please provide a course ID")
		return
	}

	for idx, crs := range courses {
		if crs.CourseId == id {
			courses = append(courses[:idx], courses[idx+1:]...)
			json.NewEncoder(w).Encode(fmt.Sprintf("Course with courseId %s is deleted", id))
			return
		}
	}

	w.WriteHeader(http.StatusNotFound)
	json.NewEncoder(w).Encode("No course found with given id")
}

/*
json.NewEncoder(w): Creates a streaming JSON encoder attached to w (your HTTP response writer),
so encoded bytes go straight out to the HTTP response stream rather than first building a standalone byte slice in memory.
.Encode(courses): Marshals courses (like a slice or struct) into JSON and writes it to w, automatically adding a trailing newline (\n).
It also returns an error if encoding or writing fails.

json.NewEncoder(w) sets up the pipe pointing at w (http.ResponseWriter), which is how your HTTP server sends bytes back to the requester.

.Encode(courses) converts courses into JSON bytes (plus a newline) and writes them into that pipe (w).

One tiny detail: NewEncoder(w) doesn't send the bytes over the network by itself—it just wraps w so .Encode(...) can write JSON bytes straight into w,
and the HTTP server handles shipping those bytes back to the client.

Map returns 2 values
First value: The value stored for that key—or the type's zero value (like "" for string, 0 for int, false for bool) if the key isn't there.

Second value (ok): true if the key exists in the map, or false if it doesn't.
*/
