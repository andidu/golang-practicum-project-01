package datastorage

type MockStorage struct {
	userMap   map[string]string
	orderMap  map[uint64]string
	secretKey string
}

func NewMockDataStorage(secretKey string) MockStorage {
	return MockStorage{
		userMap:   map[string]string{},
		orderMap:  map[uint64]string{},
		secretKey: secretKey,
	}
}

func (s MockStorage) DoesUserExist(login string) bool {
	_, ok := s.userMap[login]
	return ok
}

func (s MockStorage) VerifyPassword(login, pasword string) bool {
	if !s.DoesUserExist(login) {
		return false
	}
	return s.userMap[login] == pasword
}

func (s MockStorage) NewUser(login, password string) {
	s.userMap[login] = password
}

func (s MockStorage) GetUserByOrder(orderId uint64) (string, bool) {
	v, ok := s.orderMap[orderId]
	return v, ok
}

func (s MockStorage) NewOrder(orderId uint64, login string) {
	s.orderMap[orderId] = login
}
