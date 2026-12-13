package main

import (
	"encoding/json"
	"fmt"
	"math/rand"
	"os"
	"path/filepath"
	"strconv"
	"syscall"
	"unsafe"
)

var u = syscall.NewLazyDLL("user32.dll")
var k = syscall.NewLazyDLL("kernel32.dll")
var g = syscall.NewLazyDLL("gdi32.dll")

func call(d *syscall.LazyDLL, n string, a ...uintptr) uintptr {
	v, _, _ := d.NewProc(n).Call(a...)
	return v
}
func s(t string) uintptr      { p, _ := syscall.UTF16PtrFromString(t); return uintptr(unsafe.Pointer(p)) }
func set(h uintptr, t string) { call(u, "SetWindowTextW", h, s(t)) }

type Q struct{ a, b, c, d, e string }

func (q *Q) UnmarshalJSON(b []byte) error {
	var v [5]string
	if err := json.Unmarshal(b, &v); err != nil {
		return err
	}
	*q = Q{v[0], v[1], v[2], v[3], v[4]}
	return nil
}

var decks = [][]Q{
	{{"عِلْمٌ", "İlim, bilgi", "Yol", "Kalp", "ع ل م kökü; عَالِم bilen kişidir."}, {"حِكْمَةٌ", "Hikmet", "Haber", "Gece", "Bilgelik ve isabetli anlayış."}, {"سَبِيلٌ", "Yol", "Kitap", "Soru", "في سبيل الله: Allah yolunda."}, {"يَنْبَغِي", "Gerekir, uygun olur", "Yazdı", "Gördü", "Klasik eserlerde gereklilik bildirir."}, {"دَلِيلٌ", "Delil", "Defter", "Ders", "Çoğulu: أَدِلَّة"}, {"قَوْلٌ", "Söz, görüş", "Zaman", "Fiil", "قَالَ: söyledi."}, {"مَسْأَلَةٌ", "Mesele, konu", "Mescit", "Öğrenci", "Çoğulu: مَسَائِل"}},
	{{"كَتَبَ", "Yazdı", "Yazar", "Yaz!", "Mâzi fiil."}, {"يَكْتُبُ", "Yazar, yazıyor", "Yazdı", "Yazılmış", "Muzâri fiil."}, {"اُكْتُبْ", "Yaz!", "Kitap", "Yazdı", "Emir fiili."}, {"كَاتِبٌ", "İsm-i fâil", "Mastar", "İsm-i mefûl", "فَاعِل vezni: işi yapan."}, {"مَكْتُوبٌ", "İsm-i mefûl", "Emir", "İsm-i fâil", "مَفْعُول vezni: yazılmış."}, {"عَلَّمَ", "Öğretti", "Öğrendi", "Bildi", "Tef‘îl babı."}, {"تَعَلَّمَ", "Öğrendi", "Öğretti", "Yazdı", "Tefe‘‘ul babı."}},
	{{"الْعِلْمُ نَافِعٌ — الْعِلْمُ", "Mübteda", "Fâil", "Mefûl", "İsim cümlesinin başlangıcı."}, {"قَرَأَ الطَّالِبُ الْكِتَابَ — الطَّالِبُ", "Fâil", "Haber", "Mefûl", "Okuma işini yapan, merfû."}, {"قَرَأَ الطَّالِبُ الْكِتَابَ — الْكِتَابَ", "Mefûl bih", "Fâil", "Haber", "Okunan nesne, mansub."}, {"فِي الْبَيْتِ — الْبَيْتِ", "Mecrûr", "Merfû", "Mansub", "Harf-i cerden sonra gelir."}, {"كِتَابُ الطَّالِبِ — الطَّالِبِ", "Muzâfun ileyh", "Fâil", "Mübteda", "İsim tamlamasının ikinci unsuru."}},
	{{"العلم نور", "İlim nurdur.", "Kitap güzeldir.", "Kalp temizdir.", "العلم: ilim; نور: nur."}, {"من طلب العلم صبر", "İlim isteyen sabreder.", "Öğrenci yazdı.", "Sabır kolaydır.", "من: her kim; طلب: istedi; صبر: sabretti."}, {"لا ينفع العلم بلا عمل", "İlim amelsiz fayda vermez.", "Amel kolaydır.", "Kitap faydalıdır.", "لا: olumsuzluk; بلا: olmaksızın."}, {"قال المصنف رحمه الله", "Müellif dedi ki, Allah ona rahmet etsin.", "Öğrenci okudu.", "Yazar bitirdi.", "قال: dedi; المصنف: müellif."}, {"اعلم أن العلم سبب الفهم", "Bil ki ilim anlamanın sebebidir.", "İlim zordur.", "Kitabı yaz.", "اعلم: bil; سبب: sebep; الفهم: anlama."}}}

type Progress struct {
	XP, Correct, Attempts int
	Mastered              map[string]bool
	Wrong                 map[string]bool
}

var progress = Progress{Mastered: map[string]bool{}, Wrong: map[string]bool{}}
var mode, idx, xp, streak int
var status uintptr
var packStatus string
var review bool

func key(q Q) string { return q.a + "|" + q.b }
func save() {
	progress.XP = xp
	b, _ := json.MarshalIndent(progress, "", "  ")
	if err := os.WriteFile(path, b, 0600); err != nil {
		set(status, "Kayıt hatası: "+err.Error())
	}
}
func update() {
	set(score, fmt.Sprintf("%d XP   |   Seri: %d   |   Soru %d/%d", xp, streak, idx+1, len(decks[mode])))
	set(status, fmt.Sprintf("Öğrenilen: %d  |  Doğru: %d/%d  |  Tekrar: %d  |  %s", len(progress.Mastered), progress.Correct, progress.Attempts, len(progress.Wrong), packStatus))
}
func reviewDeck() {
	var a []Q
	for _, d := range decks[:4] {
		for _, q := range d {
			if progress.Wrong[key(q)] {
				a = append(a, q)
			}
		}
	}
	decks[4] = a
}

var answered bool
var opts []string
var title, question, feedback, score uintptr
var buttons [3]uintptr
var path string
var font, arab uintptr

func child(parent uintptr, cl, t string, x, y, w, h, id int, f uintptr) uintptr {
	v := call(u, "CreateWindowExW", 0, s(cl), s(t), 0x50000000, uintptr(x), uintptr(y), uintptr(w), uintptr(h), parent, uintptr(id), 0, 0)
	call(u, "SendMessageW", v, 0x30, f, 1)
	return v
}
func current() Q { return decks[mode][idx] }
func render() {
	q := current()
	answered = false
	set(title, []string{"Kelime avı", "Sarf laboratuvarı", "Nahiv dedektifi: son kelimenin görevi", "Harekesiz metin: doğru çeviriyi seç", "Yanlışlarını tekrar et"}[mode])
	set(question, q.a)
	opts = []string{q.b, q.c, q.d}
	rand.Shuffle(3, func(i, j int) { opts[i], opts[j] = opts[j], opts[i] })
	for i, b := range buttons {
		set(b, opts[i])
		call(u, "EnableWindow", b, 1)
	}
	set(feedback, "Doğru seçeneği işaretle. Her doğru cevap 10 XP.")
	update()
}
func proc(h, m, w, l uintptr) uintptr {
	switch m {
	case 2:
		call(u, "PostQuitMessage", 0)
		return 0
	case 0x111:
		id := int(w & 65535)
		if id >= 10 && id <= 14 {
			if id == 14 {
				reviewDeck()
				if len(decks[4]) == 0 {
					set(feedback, "Tekrar edilecek yanlış cevap yok.")
					return 0
				}
			}
			mode = id - 10
			idx = 0
			render()
		} else if id >= 20 && id <= 22 && !answered {
			answered = true
			q := current()
			progress.Attempts++
			if opts[id-20] == q.b {
				progress.Correct++
				if !progress.Mastered[key(q)] {
					xp += 10
					progress.Mastered[key(q)] = true
				}
				delete(progress.Wrong, key(q))
				streak++
				set(feedback, "Doğru!  "+q.e)
			} else {
				progress.Wrong[key(q)] = true
				streak = 0
				set(feedback, "Doğru cevap: "+q.b+" — "+q.e)
			}
			for _, b := range buttons {
				call(u, "EnableWindow", b, 0)
			}
			update()
			save()
		} else if id == 30 {
			idx = (idx + 1) % len(decks[mode])
			render()
		} else if id == 31 {
			set(feedback, "İpucu: "+current().e)
		}
		return 0
	}
	return call(u, "DefWindowProcW", h, m, w, l)
}

type WC struct {
	style                               uint32
	proc                                uintptr
	ce, we                              int32
	inst, icon, cursor, bg, menu, class uintptr
}
type MSG struct {
	hwnd    uintptr
	msg     uint32
	w, l    uintptr
	time    uint32
	x, y    int32
	private uint32
}

func main() {
	dir, _ := os.UserConfigDir()
	path = filepath.Join(dir, "Miftah-progress.json")
	b, err := os.ReadFile(path)
	if err == nil {
		json.Unmarshal(b, &progress)
		xp = progress.XP
	} else {
		old, _ := os.ReadFile(filepath.Join(dir, "Miftah-xp.txt"))
		xp, _ = strconv.Atoi(string(old))
	}
	if progress.Mastered == nil {
		progress.Mastered = map[string]bool{}
	}
	if progress.Wrong == nil {
		progress.Wrong = map[string]bool{}
	}
	exe, _ := os.Executable()
	raw, err := os.ReadFile(filepath.Join(filepath.Dir(exe), "dersler.json"))
	packStatus = "Temel dersler"
	if err == nil {
		var extra [][]Q
		if json.Unmarshal(raw, &extra) == nil && len(extra) == 4 {
			for i, d := range extra {
				for _, q := range d {
					if q.a != "" && q.b != "" && q.c != "" && q.d != "" {
						decks[i] = append(decks[i], q)
					}
				}
			}
			packStatus = "Ek paket açık"
		} else {
			packStatus = "Paket okunamadı"
		}
	}
	decks = append(decks, nil)
	inst := call(k, "GetModuleHandleW", 0)
	cl := s("MiftahWindow")
	wc := WC{proc: syscall.NewCallback(proc), inst: inst, cursor: call(u, "LoadCursorW", 0, 32512), bg: 6, class: cl}
	call(u, "RegisterClassW", uintptr(unsafe.Pointer(&wc)))
	h := call(u, "CreateWindowExW", 0, cl, s("Miftâhu'l-Arabiyye — Klasik Arapça Akademisi"), 0x10CA0000, 100, 80, 790, 720, 0, 0, inst, 0)
	font = call(g, "CreateFontW", 20, 0, 0, 0, 400, 0, 0, 0, 1, 0, 0, 0, 0, s("Segoe UI"))
	arab = call(g, "CreateFontW", 34, 0, 0, 0, 400, 0, 0, 0, 1, 0, 0, 0, 0, s("Traditional Arabic"))
	score = child(h, "STATIC", "", 20, 18, 730, 35, 0, font)
	for i, t := range []string{"Kelime avı", "Sarf", "Nahiv", "Metin okuma", "Tekrar"} {
		child(h, "BUTTON", t, 20+i*147, 65, 140, 48, 10+i, font)
	}
	title = child(h, "STATIC", "", 20, 130, 730, 35, 0, font)
	question = child(h, "STATIC", "", 20, 175, 730, 90, 0, arab)
	for i := 0; i < 3; i++ {
		buttons[i] = child(h, "BUTTON", "", 20, 270+i*55, 730, 48, 20+i, font)
	}
	feedback = child(h, "STATIC", "", 20, 445, 730, 65, 0, font)
	child(h, "BUTTON", "İpucu", 20, 520, 180, 48, 31, font)
	child(h, "BUTTON", "Sonraki soru >", 400, 520, 350, 48, 30, font)
	status = child(h, "STATIC", "", 20, 585, 730, 45, 0, font)
	render()
	var msg MSG
	for call(u, "GetMessageW", uintptr(unsafe.Pointer(&msg)), 0, 0, 0) > 0 {
		call(u, "TranslateMessage", uintptr(unsafe.Pointer(&msg)))
		call(u, "DispatchMessageW", uintptr(unsafe.Pointer(&msg)))
	}
}
