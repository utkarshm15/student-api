package sqlite

import (
	"database/sql"
	"fmt"

	_ "github.com/mattn/go-sqlite3"
	"github.com/utkarshm15/student-api/internal/config"
	"github.com/utkarshm15/student-api/internal/types"
)

type Sqlite struct {
	storage *sql.DB
}

func New(cfg *config.Config) (*Sqlite,error){
	storage,err := sql.Open("sqlite3",cfg.StoragePath)

	if err!=nil{
		return nil,err
	}

	_ ,err =storage.Exec(`
		CREATE TABLE IF NOT EXISTS student(
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			name TEXT,
			email TEXT,
			age INTEGER
		);
	`)

	if err!=nil{
		return nil,err
	}

	
	
	return &Sqlite{
		storage: storage,
	},nil
}

func (s *Sqlite) CreateStudent(name string,email string, age int) (int64,error){
	stmt, err := s.storage.Prepare(`
		INSERT INTO student(name,email,age) VALUES(?,?,?)
	`)

	if err!=nil{
		return 0,err
	}
	
	defer stmt.Close()

	result,err := stmt.Exec(name,email,age)

	if err!=nil{
		return 0,err
	}

	lastId,err := result.LastInsertId()

	if err!=nil{
		return 0,err
	}

	return lastId,nil

}

func (s *Sqlite) DeleteStudent(id int64) error{
	stmt,err := s.storage.Prepare(`DELETE FROM student WHERE id=?`)

	if err!=nil{
		return err
	}

	defer stmt.Close()
	res,err := stmt.Exec(id)

	if err!=nil{
		return err
	}
	count,err := res.RowsAffected() 

	if err!=nil{
		return err
	}

	if count == 0 {
		return fmt.Errorf("student does not exist")
	}

	

	return nil
}

func (s *Sqlite) GetStudent(id int64) (*types.Student,error) {
	row:= s.storage.QueryRow(`SELECT * FROM student WHERE id=?`,id)
	student := types.Student{}

	err := row.Scan(&student.Id,&student.Name,&student.Email,&student.Age)

	if err!=nil{
		return nil,err
	}


	return &student,nil
}

func (s *Sqlite) GetAllStudent() ([]types.Student,error) {
	

	rows,err :=s.storage.Query(`SELECT id,name,email,age FROM student`)
	if err!=nil{
		return nil,err
	}
	defer rows.Close()
	students := make([]types.Student,0)
	for rows.Next(){
		var student types.Student
		err := rows.Scan(&student.Id,&student.Name,&student.Email,&student.Age)
		if err!=nil{
			return nil,err
		}
		students = append(students, student)
	}
	return students,nil
}