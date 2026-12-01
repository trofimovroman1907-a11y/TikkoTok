package seed

import (
	"database/sql"
	"log"

	"github.com/CodingFervor/douyin-clone/backend/internal/model"
	"github.com/CodingFervor/douyin-clone/backend/internal/repository"
)

// Run seeds users, videos, and comments if empty (idempotent).
// The demo content shipped with the TikkoTok fork is self-hosted: the clips in
// data/uploads/seed and the covers/avatars in data/images are produced by
// scripts/build-seed-media.py, so the feed works without any external CDN.
func Run(db *sql.DB) {
	userRepo := repository.NewUserRepo(db)
	videoRepo := repository.NewVideoRepo(db)
	commentRepo := repository.NewCommentRepo(db)

	if u, _ := userRepo.FindByUsername("admin"); u == nil && !userRepo.Exists("admin") {
		users := []model.User{
			{Username: "admin", Password: "admin123", Nickname: "TikkoTok", Avatar: "/images/avatars/dance.jpg", Bio: "Официальный аккаунт TikkoTok ⚡", City: "Москва", Latitude: 55.7558, Longitude: 37.6173},
			{Username: "nova.rae", Password: "tiktok123", Nickname: "Nova Rae", Avatar: "/images/avatars/dance.jpg", Bio: "Танцую в неоне, живу ночью 🌀", City: "Санкт-Петербург", Latitude: 59.9343, Longitude: 30.3351},
			{Username: "chef.bao", Password: "tiktok123", Nickname: "Chef Bao", Avatar: "/images/avatars/food.jpg", Bio: "Вок, огонь и два часа ночи 🌶", City: "Москва", Latitude: 55.7558, Longitude: 37.6173},
			{Username: "kenji.wears", Password: "tiktok123", Nickname: "Kenji", Avatar: "/images/avatars/fashion.jpg", Bio: "Один шкаф — сто образов", City: "Токио", Latitude: 35.6762, Longitude: 139.6503},
			{Username: "ollie.k", Password: "tiktok123", Nickname: "Ollie K.", Avatar: "/images/avatars/skate.jpg", Bio: "Скейт до заката 🛹", City: "Барселона", Latitude: 41.3874, Longitude: 2.1686},
			{Username: "mochi.cat", Password: "tiktok123", Nickname: "Mochi", Avatar: "/images/avatars/cat.jpg", Bio: "Главный герой этого аккаунта 😎", City: "Санкт-Петербург", Latitude: 59.9343, Longitude: 30.3351},
			{Username: "pixel.pat", Password: "tiktok123", Nickname: "Pixel Pat", Avatar: "/images/avatars/gaming.jpg", Bio: "Уютный сетап и ночные катки", City: "Казань", Latitude: 55.7963, Longitude: 49.1088},
			{Username: "aurora.fields", Password: "tiktok123", Nickname: "Aurora Fields", Avatar: "/images/avatars/fjord.jpg", Bio: "Рассветы, фьорды, походы 🌅", City: "Берген", Latitude: 60.3913, Longitude: 5.3221},
			{Username: "fitwithlena", Password: "tiktok123", Nickname: "Lena", Avatar: "/images/avatars/fitness.jpg", Bio: "10 минут в день — и ты в форме", City: "Москва", Latitude: 55.7558, Longitude: 37.6173},
			{Username: "lofi.room", Password: "tiktok123", Nickname: "Lo-Fi Room", Avatar: "/images/avatars/studio.jpg", Bio: "Биты из кухонных звуков 🎧", City: "Санкт-Петербург", Latitude: 59.9343, Longitude: 30.3351},
			{Username: "tiny.desk", Password: "tiktok123", Nickname: "Tiny Desk", Avatar: "/images/avatars/print.jpg", Bio: "Печатаю миры высотой 3 см", City: "Новосибирск", Latitude: 55.0084, Longitude: 82.9357},
		}
		for i := range users {
			if err := userRepo.Create(&users[i]); err != nil {
				log.Printf("seed user: %v", err)
			}
		}
		_, _ = db.Exec(`UPDATE users SET followers_count=?, likes_count=? WHERE id=2`, 1280000, 8900000)
		_, _ = db.Exec(`UPDATE users SET followers_count=?, likes_count=? WHERE id=3`, 890000, 5200000)
		_, _ = db.Exec(`UPDATE users SET followers_count=?, likes_count=? WHERE id=4`, 2300000, 15000000)
		_, _ = db.Exec(`UPDATE users SET followers_count=?, likes_count=? WHERE id=5`, 560000, 3200000)
		_, _ = db.Exec(`UPDATE users SET followers_count=?, likes_count=? WHERE id=6`, 4100000, 61000000)
		_, _ = db.Exec(`UPDATE users SET followers_count=?, likes_count=? WHERE id=7`, 720000, 4100000)
		_, _ = db.Exec(`UPDATE users SET followers_count=?, likes_count=? WHERE id=8`, 1900000, 12000000)
		_, _ = db.Exec(`UPDATE users SET followers_count=?, likes_count=? WHERE id=9`, 340000, 1900000)
		_, _ = db.Exec(`UPDATE users SET followers_count=?, likes_count=? WHERE id=10`, 280000, 1400000)
		_, _ = db.Exec(`UPDATE users SET followers_count=?, likes_count=? WHERE id=11`, 95000, 410000)
	}

	var vidCount int
	_ = db.QueryRow(`SELECT COUNT(*) FROM videos`).Scan(&vidCount)
	if vidCount == 0 {
		type seedVideo struct {
			slug  string
			title string
			desc  string
			tags  string
			music string
			plays int
			likes int
			cmts  int
			shr   int
		}
		seeds := []seedVideo{
			{"dance", "POV: бит падает, а гравитация — нет", "Снимали 12 дублей в дождь, и это лучший 🌧️ #dance #neon", "танцы,неон,ночь", "NIGHTSHIFT — Neon Bloom", 4200000, 812000, 12400, 33100},
			{"food", "Вок-хей в два часа ночи", "Огонь, дым и лапша. Рецепт в следующем видео 🌶️", "еда,стритфуд,огонь", "Wok Fire — Chef Bao", 2700000, 431000, 8900, 21000},
			{"fashion", "Одна куртка — три образа", "Какой образ заходит больше? Пиши 1, 2 или 3 🧥", "стиль,streetwear,образ", "TOKYO 3AM — Kenji", 1900000, 287000, 5400, 12800},
			{"skate", "47-я попытка. Оно того стоило", "Тот момент, когда доска наконец слушается 🛹", "скейт,спорт,город", "Golden Hour — Ollie K.", 3400000, 612000, 9900, 27500},
			{"cat", "Он уверен, что он главный герой", "Солнцезащитные очки — его, диван — тоже 😎", "коты,мемы,милота", "Cute Loop — Mochi", 6100000, 1450000, 24300, 61000},
			{"gaming", "Тур по уютному сетапу 2026", "Собрал мечту за два года. Спрашивайте про железо 💜", "сетап,гейминг,уют", "Midnight Setup — Pixel Pat", 1500000, 224000, 4600, 9800},
			{"fjord", "Рассвет над фьордом, без фильтров", "Встали в 4 утра — и не пожалели 🌅", "путешествия,норвегия,рассвет", "Fjord Morning — Aurora Fields", 2900000, 517000, 7800, 19400},
			{"fitness", "10 минут кора, без инвентаря", "Сохраняй, чтобы повторить утром 💪", "фитнес,тренировка,утро", "Core Routine — Lena", 980000, 143000, 3100, 6200},
			{"studio", "Сделал бит из звуков кухни", "Чайник, ложки и стиральная машина. Звучит? 🎧", "музыка,бит,студия", "Kitchen Beat — Lo-Fi Room", 1200000, 198000, 3900, 8100},
			{"print", "Печатаю город высотой 3 см", "Каждый слой — минута жизни. Финальный таймлапс в конце 🏙️", "3dпечать,миниатюры,крафт", "Tiny City — Tiny Desk", 760000, 112000, 2400, 5100},
		}

		for i, s := range seeds {
			v := model.VideoInput{
				Title:       s.title,
				Description: s.desc,
				VideoURL:    "/uploads/seed/" + s.slug + ".mp4",
				CoverURL:    "/images/seed/" + s.slug + ".jpg",
				Duration:    7,
				Tags:        s.tags,
				Music:       s.music,
			}
			authorID := int64(i) + 2
			id, err := videoRepo.Create(&v, authorID)
			if err != nil {
				log.Printf("seed video %d: %v", i, err)
				continue
			}
			_, _ = db.Exec(`UPDATE videos SET plays=?, likes=?, comments_count=?, shares=? WHERE id=?`, s.plays, s.likes, s.cmts, s.shr, id)
		}
	}

	// Seed a few comments
	if n, _ := commentRepo.Count(); n == 0 {
		comments := []model.Comment{
			{VideoID: 1, UserID: 2, Username: "Nova Rae", Avatar: "/images/avatars/dance.jpg", Content: "Это заняло 12 дублей, но результат 🔥"},
			{VideoID: 1, UserID: 6, Username: "Mochi", Avatar: "/images/avatars/cat.jpg", Content: "Свет в кадре просто космос"},
			{VideoID: 2, UserID: 1, Username: "TikkoTok", Avatar: "/images/avatars/dance.jpg", Content: "Этот звук огня в 2 ночи разбудил соседей 😅"},
			{VideoID: 3, UserID: 8, Username: "Aurora Fields", Avatar: "/images/avatars/fjord.jpg", Content: "Второй образ — лучший, спорить бесполезно"},
			{VideoID: 4, UserID: 5, Username: "Ollie K.", Avatar: "/images/avatars/skate.jpg", Content: "47 попыток и ни одного перелома, рекорд"},
			{VideoID: 5, UserID: 3, Username: "Chef Bao", Avatar: "/images/avatars/food.jpg", Content: "Он выглядит так, будто платит за аренду 😹"},
			{VideoID: 7, UserID: 9, Username: "Lena", Avatar: "/images/avatars/fitness.jpg", Content: "Добавила в список «куда поехать»"},
			{VideoID: 9, UserID: 10, Username: "Lo-Fi Room", Avatar: "/images/avatars/studio.jpg", Content: "Чайник в этой партии — главный герой"},
			{VideoID: 10, UserID: 4, Username: "Kenji", Avatar: "/images/avatars/fashion.jpg", Content: "Хочу такой же город на полке"},
		}
		for _, c := range comments {
			_ = commentRepo.Create(&c)
		}
	}

	log.Println("seed: tikkotok demo content ensured")
}
