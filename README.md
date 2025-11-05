# 📋 Go + Alpine.js CRUD with Pagination

A lightweight full-stack CRUD application using **Go (Gin Framework + GORM)** as the backend API and **Alpine.js + Bootstrap 5** as the frontend.  
Includes pagination, CORS handling, and basic validation.

---

## 🚀 Features

- ✅ Create, Read, Update, Delete (CRUD) operations  
- 🔄 Pagination support for posts  
- ⚙️ RESTful API built with Gin  
- 🗄️ PostgreSQL database with GORM ORM  
- 💅 Responsive frontend using Bootstrap 5 + Alpine.js  
- 🌐 CORS support for frontend-backend communication  

---

## 🛠️ Tech Stack

**Backend:**  
- Go 1.23+  
- Gin Framework  
- GORM  
- PostgreSQL  

**Frontend:**  
- Alpine.js 3  
- Bootstrap 5  

---

## 🧩 Project Structure
todo/
├── backend/
│ ├── config/
│ │ └── database.go
│ ├── controller/
│ │ └── post_controller.go
│ ├── models/
│ │ └── post.go
│ ├── main.go
├── frontend/
│ └── index.html