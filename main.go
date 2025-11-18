package main

import (
	"log"
	"net/http"
	"time"
)

// A hardcoded username and password for demonstration
const (
	DemoUser = "user"
	DemoPass = "password"
)

func main() {
	// Serves the login page (index.html)
	http.HandleFunc("/", serveLogin)

	// Handles the login form submission
	http.HandleFunc("/login", loginHandler)

	// Serves the protected page (protected.html)
	http.HandleFunc("/protected", serveProtected)

	// Handles logging out
	http.HandleFunc("/logout", logoutHandler)

	log.Println("Server starting on :8080...")
	// Start the server
	if err := http.ListenAndServe(":8080", nil); err != nil {
		log.Fatal(err)
	}
}

// serveLogin serves the login page.
// If the user is already logged in, it redirects them to the protected page.
func serveLogin(w http.ResponseWriter, r *http.Request) {
	// Check if user is already authenticated
	if _, err := r.Cookie("session_token"); err == nil {
		http.Redirect(w, r, "/protected", http.StatusFound)
		return
	}

	// Show the login page
	http.ServeFile(w, r, "index.html")
}

// loginHandler processes the login form.
func loginHandler(w http.ResponseWriter, r *http.Request) {
	// We only accept POST requests for login
	if r.Method != http.MethodPost {
		http.Redirect(w, r, "/", http.StatusMethodNotAllowed)
		return
	}

	// Parse the form data from the request
	if err := r.ParseForm(); err != nil {
		http.Error(w, "Failed to parse form", http.StatusBadRequest)
		return
	}

	// Get the username and password from the form
	username := r.FormValue("username")
	password := r.FormValue("password")

	// --- Authentication Check ---
	// In a real app, you would check this against a database.
	// Here, we just use our hardcoded values.
	if username == DemoUser && password == DemoPass {
		// --- Success! ---
		// Set a session cookie to remember the user.
		// This is a simple cookie for demonstration.
		// A real app would use secure, session-only (MaxAge=0) cookies
		// and a proper session management system.
		http.SetCookie(w, &http.Cookie{
			Name:    "session_token",
			Value:   "user-is-authenticated", // In real app, this would be a secure token
			Path:    "/",
			Expires: time.Now().Add(1 * time.Hour), // Cookie lasts for 1 hour
		})

		// Redirect to the protected page
		http.Redirect(w, r, "/protected", http.StatusFound)
	} else {
		// --- Failure ---
		// Invalid credentials. Redirect back to the login page
		// with an error query parameter.
		http.Redirect(w, r, "/?error=1", http.StatusFound)
	}
}

// serveProtected serves the protected page.
// It checks for the session cookie first.
func serveProtected(w http.ResponseWriter, r *http.Request) {
	// Check for the authentication cookie
	_, err := r.Cookie("session_token")
	if err != nil {
		// No cookie found, user is not authenticated.
		// Redirect them to the login page.
		http.Redirect(w, r, "/", http.StatusFound)
		return
	}

	// User is authenticated, serve the protected file
	http.ServeFile(w, r, "protected.html")
}

// logoutHandler clears the session cookie and redirects to the login page.
func logoutHandler(w http.ResponseWriter, r *http.Request) {
	// Expire the cookie by setting its MaxAge to a negative number
	http.SetCookie(w, &http.Cookie{
		Name:   "session_token",
		Value:  "",
		Path:   "/",
		MaxAge: -1, // This tells the browser to delete the cookie
	})

	// Redirect to the login page
	http.Redirect(w, r, "/", http.StatusFound)
}
