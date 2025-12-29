package inventory

type Service struct {
	Repo *Repository
}

func NewService(repo *Repository) *Service {
	return &Service{Repo: repo}
}

func (s *Service) CreateItem(item *InventoryItem) error {
	return s.Repo.Create(item)
}

func (s *Service) GetAllItems(items *[]InventoryItem) error {
	return s.Repo.FindAll(items)
}

func (s *Service) GetItemByID(id uint, item *InventoryItem) error {
	return s.Repo.FindByID(id, item)
}

func (s *Service) UpdateItem(item *InventoryItem) error {
	return s.Repo.Update(item)
}

func (s *Service) DeleteItem(id uint) error {
	return s.Repo.Delete(id)
}
