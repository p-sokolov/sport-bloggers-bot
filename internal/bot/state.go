package bot

type State string

const (
    StateIdle        State = "idle"
    StateFIO         State = "fio"
    StatePhone       State = "phone"
    StateEmail       State = "email"
    StateSubscribers State = "subscribers"
    StateTopic       State = "topic"
    StateConfirm     State = "confirm"
)