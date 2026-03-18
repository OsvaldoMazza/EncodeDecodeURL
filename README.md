# ML Encode Decode URL

A simple Go web service for encoding (shortening) and decoding URLs, with access statistics for each short URL.

## Features
- **Shorten URLs**: Generate short codes for long URLs.
- **Decode URLs**: Redirect from a short code to the original URL.
- **Access Statistics**: Track how many times each short URL has been accessed.
- **In-memory Storage**: All data is stored in memory (no external database required).

## Endpoints

### 1. Encode URLs
- **POST** `/encode`
- **Request Body:**
  ```json
  {
    "urls": ["https://example.com", "https://another.com"]
  }
  ```
- **Response:**
  ```json
  {
    "results": [
      {"short_url": "http://localhost:8080/me.li/abc123"},
      {"short_url": "http://localhost:8080/me.li/def456"}
    ]
  }
  ```
- **Description:** Accepts an array of URLs and returns an array of shortened URLs.

### 2. Decode URL (Redirect)
- **GET** `/me.li/{code}`
- **Response:** HTTP 302/307 redirect to the original URL.
- **Description:** Redirects to the original URL and increments the access counter for the code.

### 3. List All URLs
- **GET** `/list`
- **Response:**
  ```json
  {
    "urls": [
      {"code": "abc123", "url": "https://example.com", "accesses": 5},
      {"code": "def456", "url": "https://another.com", "accesses": 2}
    ]
  }
  ```
- **Description:** Returns all stored short URLs, their original URLs, and the number of times each has been accessed.

### 4. Delete Short URL
- **DELETE** `/delete/{code}`
- **Response:** HTTP 204 No Content if deleted, 404 if not found.
- **Description:** Deletes the short URL mapping for the given code.

## Storage System
- Uses an in-memory Go map where the **short code** is the primary key.
- Each entry stores:
  - The original URL
  - The number of times it has been accessed
- **Note:** All data is lost when the server stops.

## How to Run
1. Make sure you have Go installed (1.18+ recommended).
2. Clone the repository.
3. Run:
   ```sh
   go run main.go
   ```
4. The server will start on `http://localhost:8080`.

## Example Usage
- Shorten URLs:
  ```sh
  curl -X POST -H "Content-Type: application/json" -d '{"urls": ["https://example.com"]}' http://localhost:8080/encode
  ```
- Redirect:
  Open the returned `short_url` in your browser.
- List all:
  ```sh
  curl http://localhost:8080/list
  ```
- Delete:
  ```sh
  curl -X DELETE http://localhost:8080/delete/abc123
  ```

## Browser Redirection
- If you open a `short_url` in your browser, you will be automatically redirected to the original (long) URL associated with that code.

## Performance (measured with Postman)
- **Encode:** 2 ms
- **Decode:** 57 ms
- **Delete:** 2 ms
- **List:** 2 ms

---

**Author:** Osvaldo Mazza
