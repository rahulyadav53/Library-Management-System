package service

type WaitingListService struct {
	waitingLists map[int][]int // bookID -> list of memberIDs
}

func (wls *WaitingListService) AddMemeberToWaitingList(bookID, memberID int) {
	wls.waitingLists[bookID] = append(wls.waitingLists[bookID], memberID)
}

func (wls *WaitingListService) GetWaitingList(bookID int) (int, bool) {

	if list, ok := wls.waitingLists[bookID]; ok && len(list) > 0 {
		next := list[0]
		wls.waitingLists[bookID] = list[1:]
		return next, true
	}
	return 0, false
}
