package datastorage

type GMDataStorage interface {
	VerifyPassword(login, pasword string) bool
	DoesUserExist(login string) bool
	NewUser(login, password string)
	GetUserByOrder(orderId uint64) (string, bool)
	NewOrder(orderId uint64, login string)
}
