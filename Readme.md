## Golang Application with Air: Markdown Example

This project demonstrates a basic Golang application using several popular libraries:

 *   **Fiber:** For building performant and efficient REST APIs.
 *   **GORM:** For interacting with a MySQL database.
 *   **bcrypt:** For securely hashing passwords.
 *   **JWT:** For generating and verifying JSON Web Tokens for authentication.
 *   **Django Template:** For rendering HTML templates with Django syntax.
 *   **Cobra:** For creating a command-line interface (CLI) for your application.

### Prerequisites

 *   **Go:** Install and configure Go.
 *   **PostgreSQL:** Install and set up a PostgreSQL database.
 *   **WeasyPrint** Install and set up weasyprint with `brew install weasyprint`

### Installation

 1.  **Clone the repository:**

     `git clone <repository_url> 2cd <repository_name>`

 2.  **Install dependencies:**

     `go get -u ./...`

 3.  **Create a `.env` file in the root directory:**

    `DB_USER="user-db"`
    `DB_PASSWORD="password-db"`
    `DB_NAME="name-db"`
    `DB_HOST="host-db"`
    `DB_PORT=port-db`

     **Replace the placeholders with your actual database credentials and a strong secret key.**

### Development

 1.  **Start the development server:**

     `go run main.go`

 2.  **Open your browser and access the application at:**

     `http://localhost:3000`

## It is recommended to use air in development mode https://github.com/aofei/air.