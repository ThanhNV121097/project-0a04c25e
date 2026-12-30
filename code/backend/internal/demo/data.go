package demo

// What the demo set is made of. Venue and person names are invented and belong
// to nobody; prices are in the range a cafe in Ho Chi Minh City charges, in VND.

type menuItem struct {
	Name, Kind string
	M          int64
	L          *int64
}

type venue struct {
	ID, Name, Area, Kind, Notes string
	Menu                        []menuItem
}

func l(n int64) *int64 { return &n }

var venues = []venue{
	{"demo-venue-1", "Hiên Cà Phê", "Quận 3", "coffee", "Sân vườn, có chỗ đậu xe máy.", []menuItem{
		{"Cà phê sữa đá", "coffee", 29000, l(35000)}, {"Bạc xỉu", "coffee", 32000, l(38000)}, {"Americano", "coffee", 35000, l(42000)},
		{"Trà đào cam sả", "tea", 42000, l(49000)}, {"Cà phê muối", "coffee", 38000, l(45000)}, {"Nước ép cam", "other", 45000, nil}}},
	{"demo-venue-2", "Trà Nhà Lá", "Quận 1", "tea", "Yên tĩnh, hợp họp nhóm nhỏ.", []menuItem{
		{"Trà sen vàng", "tea", 45000, l(52000)}, {"Trà ô long sữa", "milk_tea", 39000, l(46000)}, {"Hồng trà macchiato", "milk_tea", 42000, l(49000)},
		{"Trà đào", "tea", 40000, l(47000)}, {"Sữa tươi trân châu", "milk_tea", 38000, l(45000)}, {"Trà gạo rang", "tea", 36000, nil}}},
	{"demo-venue-3", "Góc Phố Coffee", "Bình Thạnh", "coffee", "Mở đến 23h, có phòng riêng.", []menuItem{
		{"Cà phê đen đá", "coffee", 25000, l(30000)}, {"Cà phê sữa đá", "coffee", 27000, l(33000)}, {"Latte", "coffee", 45000, l(52000)},
		{"Cappuccino", "coffee", 45000, l(52000)}, {"Cacao nóng", "other", 40000, nil}, {"Trà vải", "tea", 38000, l(44000)}}},
	{"demo-venue-4", "Sân Thượng 27", "Phú Nhuận", "coffee", "Tầng thượng, nhiều ổ cắm điện.", []menuItem{
		{"Espresso", "coffee", 30000, nil}, {"Flat white", "coffee", 48000, l(55000)}, {"Cold brew", "coffee", 45000, l(52000)},
		{"Matcha latte", "other", 52000, l(59000)}, {"Trà hoa cúc mật ong", "tea", 40000, nil}, {"Nước dừa cà phê", "coffee", 47000, l(54000)}}},
}

type person struct{ ID, Name, Email, Channel string }

// People are made-up members: they answer surveys and order, and cannot sign in
// (no password). ".invalid" is a name that can never be delivered to.
var people = []person{
	{"demo-member-1", "Lan Phạm", "lan.pham@demo.invalid", "zalo"},
	{"demo-member-2", "Huy Trần", "huy.tran@demo.invalid", "email"},
	{"demo-member-3", "Mai Lê", "mai.le@demo.invalid", "zalo"},
	{"demo-member-4", "Khoa Nguyễn", "khoa.nguyen@demo.invalid", "email"},
	{"demo-member-5", "An Võ", "an.vo@demo.invalid", "email"},
}

// meetupPlan is one meetup and everything that hangs off it. Owner is "org" (the
// organizer account) or "adm" (the admin). Pending has a letter for each of
// People: g going, p no answer yet, n not going.
type meetupPlan struct {
	Name, Description, Status, Owner string
	Venue                            int
	SlotOffsets                      []int // days from today
	Hour                             int
	People                           []int
	Pending                          string
	Guests                           []string
	ExtraInvited                     int
	CreatedDaysAgo                   int
	Orders                           bool
	Orderers                         int
	Locked                           bool
	Bill                             bool
	Split                            string
	PaidDaysAgo                      int
}

// One meetup in each of the five stages, so every screen has something to show
// whichever account is looking: the organizer owns four, the admin one.
var meetupPlans = []meetupPlan{
	{Name: "Cà phê sáng thứ Sáu", Description: "Gặp nhau trước giờ làm, chốt kế hoạch quý.", Status: "surveying", Owner: "org",
		Venue: 0, SlotOffsets: []int{9, 9, 10}, Hour: 8, People: []int{0, 1, 2, 3}, Pending: "gpgn", Guests: []string{"Quang"},
		ExtraInvited: 2, CreatedDaysAgo: 2, Split: "by_order"},
	{Name: "Trà chiều team Design", Description: "Họp nhẹ cuối tuần, ai cũng gọi một ly.", Status: "locked", Owner: "adm",
		Venue: 1, SlotOffsets: []int{4}, Hour: 15, People: []int{0, 1, 4}, Pending: "ggg", Guests: []string{"Thảo"},
		CreatedDaysAgo: 6, Orders: true, Orderers: 4, Split: "by_order"},
	{Name: "Họp mặt cuối tháng", Description: "Tổng kết tháng, đã chốt quán và giờ.", Status: "ordering", Owner: "org",
		Venue: 2, SlotOffsets: []int{1}, Hour: 19, People: []int{0, 1, 2, 3, 4}, Pending: "ggggp", Guests: []string{"Bảo", "Vy"},
		CreatedDaysAgo: 9, Orders: true, Orderers: 6, Locked: true, Split: "by_order"},
	{Name: "Cafe bàn công việc", Description: "Đã gọi xong, đang chia tiền.", Status: "split", Owner: "org",
		Venue: 3, SlotOffsets: []int{-2}, Hour: 10, People: []int{0, 1, 2, 3}, Pending: "gggg", Guests: []string{"Quang"},
		CreatedDaysAgo: 8, Orders: true, Orderers: 6, Locked: true, Bill: true, Split: "by_order", PaidDaysAgo: 1},
	{Name: "Sinh nhật Lan", Description: "Đã chia tiền và thu đủ.", Status: "settled", Owner: "adm",
		Venue: 0, SlotOffsets: []int{-20}, Hour: 18, People: []int{0, 1, 2, 4}, Pending: "gggg", Guests: []string{"Thảo", "Vy"},
		CreatedDaysAgo: 25, Orders: true, Orderers: 7, Locked: true, Bill: true, Split: "equal", PaidDaysAgo: 18},
}
