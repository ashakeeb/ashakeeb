# ASCII Art Web

## Description

A web application written in Go that converts user input into ASCII art.
The user can enter text, choose one of three banner styles (standard, shadow, or thinkertoy), and view the generated ASCII art in the browser.

## Authors

- Ali Shakeeb

## Usage

1. Clone the repository.
2. Navigate to the project directory.
3. Run the server:

```bash
go run .
```

4. Open your browser and visit:

```
http://localhost:8080
```

## Implementation details: algorithm

1. Start an HTTP server on port 8080.
2. Serve the home page containing the HTML form.
3. When the user submits the form, send a POST request to `/ascii-art`.
4. Read the submitted text and selected banner style.
5. Open the corresponding banner file from the `banners` directory.
6. Convert each character of the input into its ASCII-art representation by reading the appropriate lines from the banner file.
7. Combine all character rows to produce the final ASCII-art output.
8. Render the result in the HTML template and return it to the browser.
9. Return appropriate HTTP status codes for invalid requests, missing pages, unsupported methods, and server errors.