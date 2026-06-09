package bot

import (
	"fmt"

	tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api/v5"
)

type Handler struct {
	bot      *tgbotapi.BotAPI
	sessions map[int64]*UserSession
}

func NewHandler(bot *tgbotapi.BotAPI) *Handler {
	return &Handler{
		bot:      bot,
		sessions: make(map[int64]*UserSession),
	}
}


func (h *Handler) getSession(chatID int64) *UserSession {
	session, ok := h.sessions[chatID]

	if !ok {
		session = &UserSession{ State: StateIdle }
		h.sessions[chatID] = session
	}
	return session
}

func (h *Handler) HandleMessage(msg *tgbotapi.Message) {
	chatID := msg.Chat.ID	
	session := h.getSession(chatID)

	switch msg.Text {
	default:
	case "/start":		
		msg := tgbotapi.NewMessage(
			chatID,
			"Добро пожаловать в Ассоциацию спорт-блогеров!\n" + 
			"Для вступления необходимо заполнить короткую анкету. Нажмите кнопку ниже для начала регистрации.",
		)
		keyboard := tgbotapi.NewInlineKeyboardMarkup(
			tgbotapi.NewInlineKeyboardRow(
				tgbotapi.NewInlineKeyboardButtonData(
					"Начать регистрацию",
					"start_registration",
				),
			),
		)		
		msg.ReplyMarkup = keyboard			
		h.bot.Send(msg)
		return
	}

	switch session.State {
	case StateFIO:
		h.handleFIO(session, chatID, msg)
	case StatePhone:
		h.handlePhone(session, chatID, msg)
	case StateEmail:
		h.handleEmail(session, chatID, msg)
	case StateSubscribers:
		h.handleSubscribers(session, chatID, msg)
	}
}


func (h *Handler) handleFIO(session *UserSession, chatID int64, msg *tgbotapi.Message) {
	session.FIO = msg.Text
	session.State = StatePhone

	h.bot.Send(requestPhone(chatID))
}

func (h *Handler) handlePhone(session *UserSession, chatID int64, msg *tgbotapi.Message) {
	if msg.Contact != nil {
		session.Phone = msg.Contact.PhoneNumber
	} else {
		session.Phone = msg.Text
	}
    session.State = StateEmail

    response := tgbotapi.NewMessage(
		chatID,
		"Напишите ваш Email. На него мы отправим подтверждение регистрации и важную информацию",
	)    
	response.ReplyMarkup = tgbotapi.NewRemoveKeyboard(true)    
	h.bot.Send(response)
}

func (h *Handler) handleEmail(session *UserSession, chatID int64, msg *tgbotapi.Message) {
    session.Email = msg.Text
    session.State = StateSubscribers

    h.bot.Send(tgbotapi.NewMessage(
        chatID,
        "Укажите примерное количество ваших подписчиков на основной площадке (например, в Telegram)",
    ))
}

func (h *Handler) handleSubscribers(session *UserSession, chatID int64, msg *tgbotapi.Message) {
    session.Subscribers = msg.Text
    session.State = StateTopic

    response := tgbotapi.NewMessage(
		chatID,
		"Выберите основную тему вашего блога из предложенных вариантов",
	)
    keyboard := tgbotapi.NewInlineKeyboardMarkup(
		tgbotapi.NewInlineKeyboardRow(
			tgbotapi.NewInlineKeyboardButtonData(
				"🏀 Командные виды спорта",
				"topic_team",
			),
		),
		tgbotapi.NewInlineKeyboardRow(
			tgbotapi.NewInlineKeyboardButtonData(
				"🎾 Индивидуальные виды спорта",
				"topic_individual",
			),
		),
		tgbotapi.NewInlineKeyboardRow(
			tgbotapi.NewInlineKeyboardButtonData(
				"🏆 Фитнес и ЗОЖ",
				"topic_fitness",
			),
		),
		tgbotapi.NewInlineKeyboardRow(
			tgbotapi.NewInlineKeyboardButtonData(
				"📊 Спортивная аналитика",
				"topic_analytics",
			),
		),
		tgbotapi.NewInlineKeyboardRow(
			tgbotapi.NewInlineKeyboardButtonData(
				"🎙 Интервью и подкасты",
				"topic_podcast",
			),
		),
    ) 
	response.ReplyMarkup = keyboard

	h.bot.Send(response)
}

func (h *Handler) confirmApplication(session *UserSession, chatID int64) {
	adminChatID := int64(-5250004756)

	h.bot.Send(
		tgbotapi.NewMessage(
			adminChatID,
			buildApplication(session),
		),
	)
	msg := tgbotapi.NewMessage(
		chatID,
		"Ваша заявка успешно отправлена! Мы свяжемся с вами в ближайшее время по Email или телефону",
	)
	msg.ReplyMarkup = tgbotapi.NewRemoveKeyboard(true)
	h.bot.Send(msg)
	delete(h.sessions, chatID)
}

func buildApplication(session *UserSession) string {
	return fmt.Sprintf(
		`📋 Проверьте данные заявки

👤 ФИО:
%s

📱 Телефон:
%s

📧 Email:
%s

👥 Подписчиков:
%s

📍 Тематика:
%s`,
		session.FIO,
		session.Phone,
		session.Email,
		session.Subscribers,
		session.Topic,
	)
}


func (h *Handler) HandleCallback(callback *tgbotapi.CallbackQuery) {
	callbackConfig := tgbotapi.NewCallback(callback.ID, "")
	h.bot.Request(callbackConfig)

	// edit := tgbotapi.NewEditMessageReplyMarkup(
	// 	callback.Message.Chat.ID,
	// 	callback.Message.MessageID,
	// 	tgbotapi.InlineKeyboardMarkup{},
	// )	
	// h.bot.Send(edit)

	chatID := callback.Message.Chat.ID
	session := h.getSession(chatID)

	switch callback.Data {
	case "start_registration":
		session.State = StateFIO
		h.bot.Send(
			tgbotapi.NewMessage(
				chatID,
				"Пожалуйста, укажите ваше полное имя (ФИО), как в паспорте",
			),
		)
	case "topic_team":
		h.finishTopic(session, chatID, "🏀 Командные виды спорта")
	case "topic_individual":
		h.finishTopic(session, chatID, "🎾 Индивидуальные виды спорта")
	case "topic_fitness":
		h.finishTopic(session, chatID, "🏆 Фитнес и ЗОЖ")
	case "topic_analytics":
		h.finishTopic(session, chatID, "📊 Спортивная аналитика")
	case "topic_podcast":
		h.finishTopic(session, chatID, "🎙 Интервью и подкасты")
	case "confirm":
		h.confirmApplication(session, chatID)
	case "restart":
		h.sessions[chatID] = &UserSession{
			State: StateFIO,
		}
		h.bot.Send(
			tgbotapi.NewMessage(
				chatID,
				"Введите ФИО заново",
			),
		)
	}
}

func (h *Handler) finishTopic(session *UserSession, chatID int64, topic string) {
	session.Topic = topic
	session.State = StateConfirm

	response := tgbotapi.NewMessage(
		chatID,
		buildApplication(session)+
			"\n\nВсе данные верны? Подтвердите отправку заявки",
	)
	response.ReplyMarkup = confirmKeyboard()
	h.bot.Send(response)
}

func requestPhone(chatID int64) tgbotapi.MessageConfig {
	msg := tgbotapi.NewMessage(
		chatID,
		"Укажите ваш контактный номер телефона. Можно ввести вручную или нажать кнопку ниже.",
	)

	btn := tgbotapi.NewKeyboardButtonContact("📱 Отправить контакт")

	keyboard := tgbotapi.NewReplyKeyboard(
		tgbotapi.NewKeyboardButtonRow(btn),
	)

	keyboard.ResizeKeyboard = true
	keyboard.OneTimeKeyboard = true

	msg.ReplyMarkup = keyboard

	return msg
}

func confirmKeyboard() tgbotapi.InlineKeyboardMarkup {
	return tgbotapi.NewInlineKeyboardMarkup(
		tgbotapi.NewInlineKeyboardRow(
			tgbotapi.NewInlineKeyboardButtonData(
				"✅ Да, отправить",
				"confirm",
			),
		),
		tgbotapi.NewInlineKeyboardRow(
			tgbotapi.NewInlineKeyboardButtonData(
				"🔄 Нет, хочу исправить",
				"restart",
			),
		),
	)
}