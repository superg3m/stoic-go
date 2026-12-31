package TodoItem

import (
	"github.com/jmoiron/sqlx"
	"github.com/superg3m/stoic-go/Core/ORM"
)

type TodoItem struct {
	DB      *sqlx.DB `json:"-"`
	ID      int      `db:"ID" json:"ID"`
	OwnerID int      `db:"OwnerID" json:"OwnerID"`
	Message string   `db:"Message" json:"Message"`
	Status  int      `db:"Status" json:"Status"`
}

var DatabaseName = "stoic"

func New() *TodoItem {
	ret := new(TodoItem)

	ret.DB = ORM.GetInstance(DatabaseName)
	ret.ID = 0
	ret.OwnerID = 0
	ret.Message = ""
	ret.Status = 0

	return ret
}

func FromID(ID int) (*TodoItem, []string) {
	ret := New()
	ret.ID = ID
	read := ret.Read()
	if read.IsBad() {
		return nil, read.GetErrors()
	}

	return ret, nil
}

func AllFromFromID(ownerID int) ([]*TodoItem, error) {
	sql := `SELECT * FROM TodoItem Where OwnerID = ?`
	todos, err := ORM.FetchAll[*TodoItem](sql, ownerID)
	return todos, err
}

func init() {
	ORM.RegisterTableName(&TodoItem{}, DatabaseName)
	ORM.RegisterTableColumn("ID", "ID", ORM.KEY|ORM.AUTO_INCREMENT)
	ORM.RegisterTableColumn("OwnerID", "OwnerID")
	ORM.RegisterTableColumn("Message", "Message", ORM.UPDATABLE)
	ORM.RegisterTableColumn("Status", "Status", ORM.UPDATABLE)
}
