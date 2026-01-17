# Bookshelf Application

## User Documentation

### 1. Installation

1.  **Install Go**: Make sure you have Go installed on your system.
2.  **Open the project**: navigating to the project folder in your terminal.
3.  **Install dependencies**: Run the command:
    ```bash
    go mod tidy
    ```
4.  **Start the app**: Run the command:
    ```bash
    go run main.go
    ```
5.  **Open in Browser**: Open your web browser and go to `http://localhost:8080`.

### 2. Navigation & Usage

The application has a simple menu to help you find what you need.

-   **Dashboard (Home)**: Shows an overview of your collection.
-   **My Books**: The main list of all your books.
    -   **Search**: Use the search bar to find books by title.
    -   **Filter**: Sort books by Status (Unread, Reading, Completed) or Genre.
-   **Add Book**: A form to add a new book manually.
    -   *Note*: You must select a Publisher. Use the form to enter details. Make sure to pick a Publisher.
-   **Management**: A section to add new Authors, Genres, etc. (Found at `/manage`).

### 3. Import & Export

You can move your library data using CSV files.

-   **Export**: Go to the Books page and click "Export CSV" to save your library to a file.
-   **Import**: Use the "Import CSV" form to upload a list of books.
    -   **File Format**: The CSV must have these exact headers: `Title, Authors, ISBN, Year, Pages, Status, Publisher, Genres, Notes`.
    -   **Status options**: Unread, Reading, Completed.

---

## Technical Documentation

This section describes how the system works internally.

### System Architecture

The application is built as a single app (backend + frontend together) :
-   **Language**: Go (Golang)
-   **Web Framework**: Gin (handle HTTP requests)
-   **Database**: SQLite (stored in `library.db`)
-   **ORM**: GORM (to communicate with the database)
-   **Frontend**: HTML templates rendered by the server.

### Code Structure

-   **`main.go`**: The entry point. It connects to the database and defines all the "Routes" (URLs like `/books`, `/dashboard`).
-   **`models/`**: Contains the database structure (Schema).
    -   `models.go`: Defines objects like `Book`, `Author`, `Publisher`. It defines how they relate to each other (e.g., a Book has one Publisher).
-   **`handlers/`**: Contains the logic for the application.
    -   `books.go`: Handles listing, creating, and editing books.
    -   `dashboard.go`: Handles the home page statistics.
    -   `import.go`: Logic for reading CSV files and saving data.
    -   `manage.go`: Logic for adding extra data like Genres or Categories.
-   **`templates/`**: Contains the HTML files that the user sees in the browser.

### Key Logic

-   **Data Validation**: When importing a CSV, the app checks if the headers are correct and creates new Publishers or Authors if they don't exist yet.
-   **Database**: The app uses `library.db`. If this file is deleted, the app will create a new empty one next time it runs.