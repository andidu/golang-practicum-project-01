package datastorage

type GMDataStorage interface {
	VerifyPassword(login, pasword string) (bool, error)
	DoesUserExist(login string) (bool, error)
	NewUser(login, password string) error
	GetUserByOrder(orderId uint64) (string, bool, error)
	NewOrder(orderId uint64, login string) error
	GetOrdersByUser(login string) ([]uint64, error)
}
