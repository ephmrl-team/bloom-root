package main

/*
#include <stdlib.h>

typedef void (*chats_callback_t)(const char* json_data);
typedef void (*user_callback_t)(const char* json_data);
typedef void (*messages_callback_t)(const char* json_data);
typedef void (*messages_seen_callback_t)(const char* json_data);
typedef void (*messages_deleted_callback_t)(const char* json_data);
typedef void (*typing_callback_t)(const char* json_data);
typedef void (*error_callback_t)(const char* json_data);

static inline void call_chats_callback(chats_callback_t cb, const char* json_data) {
    if (cb != NULL) {
        cb(json_data);
    }
}

static inline void call_user_callback(user_callback_t cb, const char* json_data) {
    if (cb != NULL) {
        cb(json_data);
    }
}

static inline void call_messages_callback(messages_callback_t cb, const char* json_data) {
    if (cb != NULL) {
        cb(json_data);
    }
}

static inline void call_messages_seen_callback(messages_seen_callback_t cb, const char* json_data) {
    if (cb != NULL) {
        cb(json_data);
    }
}

static inline void call_messages_deleted_callback(messages_deleted_callback_t cb, const char* json_data) {
    if (cb != NULL) {
        cb(json_data);
    }
}

static inline void call_typing_callback(typing_callback_t cb, const char* json_data) {
    if (cb != NULL) {
        cb(json_data);
    }
}

static inline void call_error_callback(error_callback_t cb, const char* json_data) {
    if (cb != NULL) {
        cb(json_data);
    }
}
*/
import "C"
import (
	"encoding/json"
	"unsafe"

	"github.com/ephmrl-team/bloom-root/client"
	"github.com/ephmrl-team/bloom-root/domain"
	"github.com/ephmrl-team/bloom-root/logger"
	"github.com/ephmrl-team/bloom-root/version"
)

var globalClient *client.BloomClient

type ErrorResponse struct {
	Error string `json:"error"`
}

func makeErrorJSON(err error) *C.char {
	logger.Error("gateway", "request failed", "error", err)

	resp := ErrorResponse{Error: err.Error()}
	bytes, _ := json.Marshal(resp)
	return C.CString(string(bytes))
}

func makeValueJSON(key, value string) *C.char {
	resp := map[string]string{key: value}
	bytes, _ := json.Marshal(resp)
	return C.CString(string(bytes))
}

func notInitializedJSON() *C.char {
	logger.Warn("gateway", "request skipped", "reason", "client not initialized")
	return C.CString(`{"error": "client not initialized"}`)
}

//export InitClient
func InitClient(baseURL, wsURL, storagePath *C.char, encKey *C.uchar, keyLen C.int) *C.char {
	logger.Info("gateway", "client initialization started")

	goBaseURL := C.GoString(baseURL)
	goWsURL := C.GoString(wsURL)
	goStorage := C.GoString(storagePath)
	goKey := C.GoBytes(unsafe.Pointer(encKey), keyLen)

	if globalClient != nil {
		_ = globalClient.Close()
		globalClient = nil
		logger.Info("gateway", "previous client closed")
	}

	newClient := client.NewClient(goBaseURL, goWsURL, goStorage, goKey)
	if err := newClient.Initialize(); err != nil {
		_ = newClient.Close()
		logger.Error("gateway", "client initialization failed", "error", err)
		return makeErrorJSON(err)
	}
	globalClient = newClient
	logger.Success("gateway", "client initialized")
	return nil
}

//export Shutdown
func Shutdown() *C.char {
	if globalClient == nil {
		logger.Warn("gateway", "shutdown skipped", "reason", "client not initialized")
		return nil
	}

	logger.Info("gateway", "client shutdown started")

	err := globalClient.Close()
	globalClient = nil
	if err != nil {
		logger.Error("gateway", "client shutdown failed", "error", err)
		return makeErrorJSON(err)
	}

	logger.Success("gateway", "client shutdown completed")

	return nil
}

//export GetLogFilePath
func GetLogFilePath() *C.char {
	if globalClient == nil {
		return nil
	}

	return C.CString(globalClient.LogFilePath())
}

//export GetVersion
func GetVersion() *C.char {
	return C.CString(version.Version)
}

//export FreeString
func FreeString(p *C.char) {
	if p != nil {
		C.free(unsafe.Pointer(p))
	}
}

//export Register
func Register() *C.char {
	if globalClient == nil {
		return notInitializedJSON()
	}
	res, err := globalClient.Register(nil)
	if err != nil {
		return makeErrorJSON(err)
	}
	bytes, err := json.Marshal(res)
	if err != nil {
		return makeErrorJSON(err)
	}
	return C.CString(string(bytes))
}

//export Login
func Login(recoveryKey *C.char) *C.char {
	if globalClient == nil {
		return notInitializedJSON()
	}
	goRecoveryKey := C.GoString(recoveryKey)
	res, err := globalClient.Login(nil, goRecoveryKey)
	if err != nil {
		return makeErrorJSON(err)
	}
	bytes, err := json.Marshal(res)
	if err != nil {
		return makeErrorJSON(err)
	}
	return C.CString(string(bytes))
}

//export RestoreSession
func RestoreSession() *C.char {
	if globalClient == nil {
		return notInitializedJSON()
	}
	res, err := globalClient.RestoreSession()
	if err != nil {
		return makeErrorJSON(err)
	}
	bytes, err := json.Marshal(res)
	if err != nil {
		return makeErrorJSON(err)
	}
	return C.CString(string(bytes))
}

//export ClearCredentials
func ClearCredentials() {
	if globalClient != nil {
		globalClient.ClearCredentials()
	}
}

//export GetMe
func GetMe() *C.char {
	if globalClient == nil {
		return notInitializedJSON()
	}
	res, err := globalClient.GetMe(nil)
	if err != nil {
		return makeErrorJSON(err)
	}
	return C.CString(string(res))
}

//export GetOrFetchMe
func GetOrFetchMe() *C.char {
	if globalClient == nil {
		return notInitializedJSON()
	}
	res, err := globalClient.GetOrFetchMe(nil)
	if err != nil {
		return makeErrorJSON(err)
	}
	return C.CString(string(res))
}

//export SearchUsers
func SearchUsers(query *C.char) *C.char {
	if globalClient == nil {
		return notInitializedJSON()
	}
	goQuery := C.GoString(query)
	res, err := globalClient.SearchUsers(nil, goQuery)
	if err != nil {
		return makeErrorJSON(err)
	}
	return C.CString(string(res))
}

//export EditUser
func EditUser(username, displayName, description *C.char, hasUsername, hasDisplayName, hasDescription C.int) *C.char {
	if globalClient == nil {
		return notInitializedJSON()
	}
	req := &client.EditRequest{
		Username:       C.GoString(username),
		HasUsername:    hasUsername != 0,
		DisplayName:    C.GoString(displayName),
		HasDisplayName: hasDisplayName != 0,
		Description:    C.GoString(description),
		HasDescription: hasDescription != 0,
	}
	res, err := globalClient.EditUser(nil, req)
	if err != nil {
		return makeErrorJSON(err)
	}
	return C.CString(string(res))
}

//export UploadAvatar
func UploadAvatar(data *C.uchar, dataLen C.int, contentType *C.char) *C.char {
	if globalClient == nil {
		return notInitializedJSON()
	}
	if data == nil || dataLen <= 0 {
		return makeErrorJSON(domain.ErrEmptyAvatar)
	}
	goData := C.GoBytes(unsafe.Pointer(data), dataLen)
	goContentType := ""
	if contentType != nil {
		goContentType = C.GoString(contentType)
	}
	res, err := globalClient.UploadAvatar(nil, goData, goContentType)
	if err != nil {
		return makeErrorJSON(err)
	}
	return C.CString(string(res))
}

//export GetUser
func GetUser(userID *C.char) *C.char {
	if globalClient == nil {
		return notInitializedJSON()
	}
	goUserID := C.GoString(userID)
	res, err := globalClient.GetUser(nil, goUserID)
	if err != nil {
		return makeErrorJSON(err)
	}
	return C.CString(string(res))
}

//export CreateChat
func CreateChat(userID *C.char) *C.char {
	if globalClient == nil {
		return notInitializedJSON()
	}
	req := &client.CreateChatRequest{
		UserID: C.GoString(userID),
	}
	res, err := globalClient.CreateChat(nil, req)
	if err != nil {
		return makeErrorJSON(err)
	}
	return C.CString(string(res))
}

//export GetChats
func GetChats() *C.char {
	if globalClient == nil {
		return notInitializedJSON()
	}
	res, err := globalClient.GetChats(nil)
	if err != nil {
		return makeErrorJSON(err)
	}
	return C.CString(string(res))
}

//export GetLocalChats
func GetLocalChats() *C.char {
	if globalClient == nil {
		return notInitializedJSON()
	}
	res, err := globalClient.GetLocalChats()
	if err != nil {
		return makeErrorJSON(err)
	}
	return C.CString(string(res))
}

//export MuteChat
func MuteChat(chatID C.int) *C.char {
	if globalClient == nil {
		return notInitializedJSON()
	}
	res, err := globalClient.MuteChat(nil, int(chatID))
	if err != nil {
		return makeErrorJSON(err)
	}
	return C.CString(string(res))
}

//export UnmuteChat
func UnmuteChat(chatID C.int) *C.char {
	if globalClient == nil {
		return notInitializedJSON()
	}
	res, err := globalClient.UnmuteChat(nil, int(chatID))
	if err != nil {
		return makeErrorJSON(err)
	}
	return C.CString(string(res))
}

//export PinChat
func PinChat(chatID C.int) *C.char {
	if globalClient == nil {
		return notInitializedJSON()
	}
	res, err := globalClient.PinChat(nil, int(chatID))
	if err != nil {
		return makeErrorJSON(err)
	}
	return C.CString(string(res))
}

//export UnpinChat
func UnpinChat(chatID C.int) *C.char {
	if globalClient == nil {
		return notInitializedJSON()
	}
	res, err := globalClient.UnpinChat(nil, int(chatID))
	if err != nil {
		return makeErrorJSON(err)
	}
	return C.CString(string(res))
}

//export DeleteChat
func DeleteChat(chatID C.int, scope *C.char) *C.char {
	if globalClient == nil {
		return notInitializedJSON()
	}
	goScope := ""
	if scope != nil {
		goScope = C.GoString(scope)
	}
	res, err := globalClient.DeleteChat(nil, int(chatID), goScope)
	if err != nil {
		return makeErrorJSON(err)
	}
	return C.CString(string(res))
}

//export OpenChat
func OpenChat(chatID C.int) *C.char {
	if globalClient == nil {
		return notInitializedJSON()
	}
	if err := globalClient.OpenChat(int(chatID)); err != nil {
		return makeErrorJSON(err)
	}
	return nil
}

//export CloseChat
func CloseChat(chatID C.int) *C.char {
	if globalClient == nil {
		return notInitializedJSON()
	}
	if err := globalClient.CloseChat(int(chatID)); err != nil {
		return makeErrorJSON(err)
	}
	return nil
}

//export StartTyping
func StartTyping(chatID C.int) *C.char {
	if globalClient == nil {
		return notInitializedJSON()
	}
	if err := globalClient.StartTyping(int(chatID)); err != nil {
		return makeErrorJSON(err)
	}
	return nil
}

//export StopTyping
func StopTyping(chatID C.int) *C.char {
	if globalClient == nil {
		return notInitializedJSON()
	}
	if err := globalClient.StopTyping(int(chatID)); err != nil {
		return makeErrorJSON(err)
	}
	return nil
}

//export SendMessage
func SendMessage(chatID C.int, replyToID C.int, content *C.char) *C.char {
	if globalClient == nil {
		return notInitializedJSON()
	}
	goContent := C.GoString(content)

	res, err := globalClient.SendMessage(nil, int(chatID), int(replyToID), goContent)
	if err != nil {
		return makeErrorJSON(err)
	}
	return C.CString(string(res))
}

//export MarkMessagesSeen
func MarkMessagesSeen(chatID C.int, messageIDsJSON *C.char) *C.char {
	if globalClient == nil {
		return notInitializedJSON()
	}
	goMessageIDs := C.GoString(messageIDsJSON)
	var messageIDs []int
	if err := json.Unmarshal([]byte(goMessageIDs), &messageIDs); err != nil {
		return makeErrorJSON(err)
	}
	res, err := globalClient.MarkMessagesSeen(nil, int(chatID), messageIDs)
	if err != nil {
		return makeErrorJSON(err)
	}
	return C.CString(string(res))
}

//export DeleteMessage
func DeleteMessage(messageID C.int, scope *C.char) *C.char {
	if globalClient == nil {
		return notInitializedJSON()
	}
	goScope := ""
	if scope != nil {
		goScope = C.GoString(scope)
	}
	res, err := globalClient.DeleteMessage(nil, int(messageID), goScope)
	if err != nil {
		return makeErrorJSON(err)
	}
	return C.CString(string(res))
}

//export LoadMessages
func LoadMessages(chatID C.int, beforeID C.int) *C.char {
	if globalClient == nil {
		return notInitializedJSON()
	}
	res, err := globalClient.LoadMessages(nil, "", int(chatID), int(beforeID))
	if err != nil {
		return makeErrorJSON(err)
	}

	resJSON, err := json.Marshal(res)
	if err != nil {
		return makeErrorJSON(err)
	}

	return C.CString(string(resJSON))
}

//export LoadThreadMessages
func LoadThreadMessages(chatID C.int, messageID C.int, beforeID C.int, afterID C.int, count C.int) *C.char {
	if globalClient == nil {
		return notInitializedJSON()
	}

	res, err := globalClient.LoadThreadMessages(nil, int(chatID), int(messageID), int(beforeID), int(afterID), int(count))
	if err != nil {
		return makeErrorJSON(err)
	}

	return C.CString(string(res))
}

//export StartExchangeSession
func StartExchangeSession(exchangeType *C.char) *C.char {
	if globalClient == nil {
		return notInitializedJSON()
	}

	res, err := globalClient.StartExchangeSession(nil, C.GoString(exchangeType))
	if err != nil {
		return makeErrorJSON(err)
	}

	return C.CString(string(res))
}

//export Exchange
func Exchange(exchangeType, roomID, fingerprint *C.char) *C.char {
	if globalClient == nil {
		return notInitializedJSON()
	}
	goExchangeType := C.GoString(exchangeType)
	goRoomID := C.GoString(roomID)
	goFingerprint := C.GoString(fingerprint)

	recoveryKey, err := globalClient.Exchange(nil, goExchangeType, goRoomID, goFingerprint)
	if err != nil {
		return makeErrorJSON(err)
	}
	return makeValueJSON("recovery_key", recoveryKey)
}

//export CancelExchange
func CancelExchange() {
	if globalClient != nil {
		globalClient.CancelExchange()
	}
}

//export RegisterPushToken
func RegisterPushToken(tokenValue, environment *C.char) *C.char {
	if globalClient == nil {
		return notInitializedJSON()
	}
	res, err := globalClient.RegisterPushToken(nil, C.GoString(tokenValue), C.GoString(environment))
	if err != nil {
		return makeErrorJSON(err)
	}
	return C.CString(string(res))
}

//export UnregisterPushToken
func UnregisterPushToken(tokenValue *C.char) *C.char {
	if globalClient == nil {
		return notInitializedJSON()
	}
	res, err := globalClient.UnregisterPushToken(nil, C.GoString(tokenValue))
	if err != nil {
		return makeErrorJSON(err)
	}
	return C.CString(string(res))
}

//export BlockUser
func BlockUser(userID *C.char) *C.char {
	if globalClient == nil {
		return notInitializedJSON()
	}
	res, err := globalClient.BlockUser(nil, C.GoString(userID))
	if err != nil {
		return makeErrorJSON(err)
	}
	return C.CString(string(res))
}

//export UnblockUser
func UnblockUser(userID *C.char) *C.char {
	if globalClient == nil {
		return notInitializedJSON()
	}
	res, err := globalClient.UnblockUser(nil, C.GoString(userID))
	if err != nil {
		return makeErrorJSON(err)
	}
	return C.CString(string(res))
}

//export GetBlockedUsers
func GetBlockedUsers() *C.char {
	if globalClient == nil {
		return notInitializedJSON()
	}
	res, err := globalClient.GetBlockedUsers(nil)
	if err != nil {
		return makeErrorJSON(err)
	}
	return C.CString(string(res))
}

//export DeleteAccount
func DeleteAccount() *C.char {
	if globalClient == nil {
		return notInitializedJSON()
	}
	if err := globalClient.DeleteAccount(nil); err != nil {
		return makeErrorJSON(err)
	}
	return nil
}

//export ReportUser
func ReportUser(userID, reason, details *C.char) *C.char {
	if globalClient == nil {
		return notInitializedJSON()
	}
	req := &domain.ReportRequest{
		UserID: C.GoString(userID),
		Reason: C.GoString(reason),
	}
	if details != nil {
		if v := C.GoString(details); v != "" {
			req.Details = &v
		}
	}
	res, err := globalClient.ReportUser(nil, req)
	if err != nil {
		return makeErrorJSON(err)
	}
	return C.CString(string(res))
}

type cgoChatsListener struct {
	callback C.chats_callback_t
}

func (l *cgoChatsListener) OnChatsUpdated(chatsJSON []byte) {
	cStr := C.CString(string(chatsJSON))
	defer C.free(unsafe.Pointer(cStr))
	C.call_chats_callback(l.callback, cStr)
}

//export RegisterChatsCallback
func RegisterChatsCallback(cb C.chats_callback_t) {
	if globalClient != nil {
		globalClient.RegisterChatsListener(&cgoChatsListener{callback: cb})
	}
}

//export UnregisterChatsCallback
func UnregisterChatsCallback() {
	if globalClient != nil {
		globalClient.UnregisterChatsListener()
	}
}

type cgoMessagesListener struct {
	callback C.messages_callback_t
}

func (l *cgoMessagesListener) OnNewMessage(messageJSON []byte) {
	cStr := C.CString(string(messageJSON))
	defer C.free(unsafe.Pointer(cStr))
	C.call_messages_callback(l.callback, cStr)
}

//export RegisterMessagesCallback
func RegisterMessagesCallback(cb C.messages_callback_t) {
	if globalClient != nil {
		globalClient.RegisterMessagesListener(&cgoMessagesListener{callback: cb})
	}
}

//export UnregisterMessagesCallback
func UnregisterMessagesCallback() {
	if globalClient != nil {
		globalClient.UnregisterMessagesListener()
	}
}

type cgoMessagesSeenListener struct {
	callback C.messages_seen_callback_t
}

func (l *cgoMessagesSeenListener) OnMessagesSeen(messagesSeenJSON []byte) {
	cStr := C.CString(string(messagesSeenJSON))
	defer C.free(unsafe.Pointer(cStr))
	C.call_messages_seen_callback(l.callback, cStr)
}

//export RegisterMessagesSeenCallback
func RegisterMessagesSeenCallback(cb C.messages_seen_callback_t) {
	if globalClient != nil {
		globalClient.RegisterMessagesSeenListener(&cgoMessagesSeenListener{callback: cb})
	}
}

//export UnregisterMessagesSeenCallback
func UnregisterMessagesSeenCallback() {
	if globalClient != nil {
		globalClient.UnregisterMessagesSeenListener()
	}
}

type cgoMessagesDeletedListener struct {
	callback C.messages_deleted_callback_t
}

func (l *cgoMessagesDeletedListener) OnMessagesDeleted(messagesDeletedJSON []byte) {
	cStr := C.CString(string(messagesDeletedJSON))
	defer C.free(unsafe.Pointer(cStr))
	C.call_messages_deleted_callback(l.callback, cStr)
}

//export RegisterMessagesDeletedCallback
func RegisterMessagesDeletedCallback(cb C.messages_deleted_callback_t) {
	if globalClient != nil {
		globalClient.RegisterMessagesDeletedListener(&cgoMessagesDeletedListener{callback: cb})
	}
}

//export UnregisterMessagesDeletedCallback
func UnregisterMessagesDeletedCallback() {
	if globalClient != nil {
		globalClient.UnregisterMessagesDeletedListener()
	}
}

type cgoTypingListener struct {
	callback C.typing_callback_t
}

func (l *cgoTypingListener) OnTypingUpdated(typingJSON []byte) {
	cStr := C.CString(string(typingJSON))
	defer C.free(unsafe.Pointer(cStr))
	C.call_typing_callback(l.callback, cStr)
}

//export RegisterTypingCallback
func RegisterTypingCallback(cb C.typing_callback_t) {
	if globalClient != nil {
		globalClient.RegisterTypingListener(&cgoTypingListener{callback: cb})
	}
}

//export UnregisterTypingCallback
func UnregisterTypingCallback() {
	if globalClient != nil {
		globalClient.UnregisterTypingListener()
	}
}

type cgoUserListener struct {
	callback C.user_callback_t
}

func (l *cgoUserListener) OnUserUpdated(userJSON []byte) {
	cStr := C.CString(string(userJSON))
	defer C.free(unsafe.Pointer(cStr))
	C.call_user_callback(l.callback, cStr)
}

//export RegisterUserCallback
func RegisterUserCallback(cb C.user_callback_t) {
	if globalClient != nil {
		globalClient.RegisterUserListener(&cgoUserListener{callback: cb})
	}
}

//export UnregisterUserCallback
func UnregisterUserCallback() {
	if globalClient != nil {
		globalClient.UnregisterUserListener()
	}
}

type cgoBackgroundErrorListener struct {
	callback C.error_callback_t
}

func (l *cgoBackgroundErrorListener) OnBackgroundError(errorJSON []byte) {
	cStr := C.CString(string(errorJSON))
	defer C.free(unsafe.Pointer(cStr))
	C.call_error_callback(l.callback, cStr)
}

//export RegisterErrorCallback
func RegisterErrorCallback(cb C.error_callback_t) {
	if globalClient != nil {
		globalClient.RegisterBackgroundErrorListener(&cgoBackgroundErrorListener{callback: cb})
	}
}

//export UnregisterErrorCallback
func UnregisterErrorCallback() {
	if globalClient != nil {
		globalClient.UnregisterBackgroundErrorListener()
	}
}

func main() {}
