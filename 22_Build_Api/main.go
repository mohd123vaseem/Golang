package main

import (
	"encoding/json"
	"fmt"
	"net/http"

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
var courses []Course

// Middleware, helper - file
func (c *Course) IsEmpty() bool {
	return c.CourseId == "" && c.CourseName == ""
}

func main() {
	fmt.Println("Building API - Models")
	// serveHome()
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

/*
json.NewEncoder(w): Creates a streaming JSON encoder attached to w (your HTTP response writer), 
so encoded bytes go straight out to the HTTP response stream rather than first building a standalone byte slice in memory.
.Encode(courses): Marshals courses (like a slice or struct) into JSON and writes it to w, automatically adding a trailing newline (\n). 
It also returns an error if encoding or writing fails.

json.NewEncoder(w) sets up the pipe pointing at w (http.ResponseWriter), which is how your HTTP server sends bytes back to the requester.

.Encode(courses) converts courses into JSON bytes (plus a newline) and pushes them into that pipe (w).

One tiny detail: NewEncoder(w) doesn't send the bytes over the network by itself—it just wraps w so .Encode(...) can write JSON bytes straight into w, 
and the HTTP server handles shipping those bytes back to the client.
*/
