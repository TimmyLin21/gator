# **Gator \- RSS Reader**

\[TOC\]

---

Gator is a CLI-based RSS feed aggregator built in **Go**. It allows multiple users to register, follow their favorite blogs, and aggregate posts into a local **PostgreSQL** database.

## **🛠 Prerequisites**

Before installing Gator, ensure you have the following installed:

* **Go**: [Installation Guide](https://go.dev/doc/install) (Version 1.20+)  
* **Postgres**:  
  * **macOS**: brew install postgresql@15  
  * **Linux**: sudo apt update && sudo apt install postgresql postgresql-contrib  
* **Goose**: Required for database migrations.  
  ```Bash  
  go install github.com/pressly/goose/v3/cmd/goose@latest
  ```


**🚀 Installation**

1. **Clone the repository:**  
   ```Bash  
   git clone https://github.com/yourusername/gator.git  
   cd gator
   ```

2. **Install the binary:**  
   From the root of the project, run:  
   ```Bash  
   go install .
   ```
 
    >   **Note:** Ensure your $GOPATH/bin (usually \~/go/bin) is in your system's PATH to run >the gator command from any directory.  


**⚙️ Configuration**

Gator requires a connection to a PostgreSQL database to store users and feeds.

1. **Create the database:**  
   ```SQL  
   CREATE DATABASE gator;
   ```

2. **Run Migrations:**  
   Navigate to your schema directory and run:  
   ```Bash  
   goose postgres "postgres://username:@localhost:5432/gator?sslmode=disable" up
   ```

3. **Setup Config File:**  
   Create a \~/.gatorconfig.json file in your home directory:  
   ```JSON  
   {  
     "db\_url": "postgres://username:@localhost:5432/gator?sslmode=disable"  
   }
   ``` 
   >**IMPORTANT**  
   >The ?sslmode=disable flag is required for most local PostgreSQL installations to avoid >connection errors.


**💻 Usage**

All commands should be invoked using the lowercase gator binary.

| Command | Description |
| :---- | :---- |
| gator register \<name\> | Create a new user and log in automatically |
| gator login \<name\> | Switch current user context |
| gator users | List all registered users |
| gator addfeed \<name\> \<url\> | Add a new RSS feed to the system |
| gator feeds | View all available feeds |
| gator follow \<url\> | Follow a feed (for the current user) |
| gator unfollow \<url\> | Unfollow a feed |
| gator following | List all feeds followed by the current user |
| gator agg \<time\> | Fetch posts from followed feeds (e.g., 1m, 30s, 1h) |
| gator reset | **Warning:** Deletes all users and data |


**🚦 Quick Start Example**

Get started with these three steps:

1. **Register your account:**  
   ```Bash  
   gator register tim
   ```

2. **Login your account:**  
   ```Bash  
   gator login tim
   ```

3. **Add and follow a feed:**  
   ```Bash  
   gator addfeed "Boot.dev Blog" https://www.boot.dev/blog/index.xml
   ```

4. **Aggregate posts:**  
   Fetch new posts every minute:  
   ```Bash  
   gator agg 1m
   ```

---
