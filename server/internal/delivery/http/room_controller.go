package http

import (
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"strconv"
	"strings"

	"github.com/kyndverse/chat-api/internal/auth"
	"github.com/kyndverse/chat-api/internal/gateway/websocket"
	"github.com/kyndverse/chat-api/internal/helper"
	"github.com/kyndverse/chat-api/internal/model"
	"github.com/kyndverse/chat-api/internal/repository"
)

type RoomController struct {
	roomRepo *repository.RoomRepository
	userRepo *repository.UserRepository
	hub      *websocket.Hub
}

func NewRoomHandler(
	roomRepo *repository.RoomRepository, userRepo *repository.UserRepository, hub *websocket.Hub,
) *RoomController {
	return &RoomController{
		roomRepo: roomRepo,
		userRepo: userRepo,
		hub:      hub,
	}
}

func (h *RoomController) List(
	w http.ResponseWriter,
	r *http.Request,
) {
	user, ok := auth.GetAuthenticatedUser(
		r.Context(),
	)

	if !ok {
		writeJSON(
			w,
			http.StatusUnauthorized,
			map[string]any{
				"error": "unauthorized",
			},
		)

		return
	}

	rooms, err := h.roomRepo.ListForUser(
		r.Context(),
		user.ID,
	)

	if err != nil {
		log.Println(
			"failed to list rooms:",
			err,
		)

		writeJSON(
			w,
			http.StatusInternalServerError,
			map[string]any{
				"error": "internal server error",
			},
		)

		return
	}

	writeJSON(
		w,
		http.StatusOK,
		map[string]any{
			"data": rooms,
		},
	)
}

func (h *RoomController) Create(
	w http.ResponseWriter,
	r *http.Request,
) {
	user, ok := auth.GetAuthenticatedUser(
		r.Context(),
	)

	if !ok {
		writeJSON(
			w,
			http.StatusUnauthorized,
			map[string]any{
				"error": "unauthorized",
			},
		)

		return
	}

	var request model.CreateRoomRequest

	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()

	if err := decoder.Decode(&request); err != nil {
		writeJSON(
			w,
			http.StatusBadRequest,
			map[string]any{
				"error": "invalid request body",
			},
		)

		return
	}

	name := strings.TrimSpace(
		request.Name,
	)

	if len(name) < 3 || len(name) > 100 {
		writeJSON(
			w,
			http.StatusBadRequest,
			map[string]any{
				"error": "room name must be between 3 and 100 characters",
			},
		)

		return
	}

	slug := helper.Slugify(name)

	if slug == "" {
		writeJSON(
			w,
			http.StatusBadRequest,
			map[string]any{
				"error": "invalid room name",
			},
		)

		return
	}

	room, err := h.roomRepo.CreateGroup(
		r.Context(),
		name,
		slug,
		user.ID,
	)

	if err != nil {
		if errors.Is(
			err,
			repository.ErrRoomAlreadyExists,
		) {
			writeJSON(
				w,
				http.StatusConflict,
				map[string]any{
					"error": "room already exists",
				},
			)

			return
		}

		log.Println(
			"failed to create room:",
			err,
		)

		writeJSON(
			w,
			http.StatusInternalServerError,
			map[string]any{
				"error": "internal server error",
			},
		)

		return
	}

	writeJSON(
		w,
		http.StatusCreated,
		map[string]any{
			"data": room,
		},
	)
}

func (h *RoomController) AddMember(
	w http.ResponseWriter,
	r *http.Request,
) {
	currentUser, ok := auth.GetAuthenticatedUser(
		r.Context(),
	)

	if !ok {
		writeJSON(
			w,
			http.StatusUnauthorized,
			map[string]any{
				"error": "unauthorized",
			},
		)

		return
	}

	roomID, err := strconv.ParseInt(
		r.PathValue("roomID"),
		10,
		64,
	)

	if err != nil || roomID <= 0 {
		writeJSON(
			w,
			http.StatusBadRequest,
			map[string]any{
				"error": "invalid room id",
			},
		)

		return
	}

	room, err := h.roomRepo.FindByID(
		r.Context(),
		roomID,
	)

	if errors.Is(err, repository.ErrRoomNotFound) {
		writeJSON(
			w,
			http.StatusNotFound,
			map[string]any{
				"error": "room not found",
			},
		)

		return
	}

	if err != nil {
		log.Println(
			"find room error:",
			err,
		)

		writeJSON(
			w,
			http.StatusInternalServerError,
			map[string]any{
				"error": "internal server error",
			},
		)

		return
	}

	if room.Type == model.RoomTypeDefault {
		writeJSON(
			w,
			http.StatusBadRequest,
			map[string]any{
				"error": "default room does not require membership",
			},
		)

		return
	}

	/*
		System admin boleh manage semua group.

		Jika bukan system admin,
		cek apakah user owner/admin room.
	*/
	if currentUser.Role != "admin" {
		role, err := h.roomRepo.FindMemberRole(
			r.Context(),
			roomID,
			currentUser.ID,
		)

		if err != nil ||
			(role != model.RoomMemberOwner &&
				role != model.RoomMemberAdmin) {

			writeJSON(
				w,
				http.StatusForbidden,
				map[string]any{
					"error": "you cannot manage this room",
				},
			)

			return
		}
	}

	var request model.AddRoomMemberRequest

	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()

	if err := decoder.Decode(&request); err != nil {
		writeJSON(
			w,
			http.StatusBadRequest,
			map[string]any{
				"error": "invalid request body",
			},
		)

		return
	}

	username := strings.ToLower(
		strings.TrimSpace(request.Username),
	)

	if username == "" {
		writeJSON(
			w,
			http.StatusBadRequest,
			map[string]any{
				"error": "username is required",
			},
		)

		return
	}

	targetUser, err := h.userRepo.FindByUsername(
		r.Context(),
		username,
	)

	if errors.Is(err, repository.ErrUserNotFound) {
		writeJSON(
			w,
			http.StatusNotFound,
			map[string]any{
				"error": "user not found",
			},
		)

		return
	}

	if err != nil {
		log.Println(
			"find user error:",
			err,
		)

		writeJSON(
			w,
			http.StatusInternalServerError,
			map[string]any{
				"error": "internal server error",
			},
		)

		return
	}

	member, err := h.roomRepo.AddMember(
		r.Context(),
		roomID,
		targetUser.ID,
		model.RoomMemberUser,
	)

	if errors.Is(err, repository.ErrRoomMemberExists) {
		writeJSON(
			w,
			http.StatusConflict,
			map[string]any{
				"error": "user is already a member",
			},
		)

		return
	}

	if err != nil {
		log.Println(
			"add room member error:",
			err,
		)

		writeJSON(
			w,
			http.StatusInternalServerError,
			map[string]any{
				"error": "internal server error",
			},
		)

		return
	}

	writeJSON(
		w,
		http.StatusCreated,
		map[string]any{
			"data": member,
		},
	)
}

func (h *RoomController) ListMembers(
	w http.ResponseWriter,
	r *http.Request,
) {
	currentUser, ok := auth.GetAuthenticatedUser(
		r.Context(),
	)

	if !ok {
		writeJSON(
			w,
			http.StatusUnauthorized,
			map[string]any{
				"error": "unauthorized",
			},
		)

		return
	}

	roomID, err := strconv.ParseInt(
		r.PathValue("roomID"),
		10,
		64,
	)

	if err != nil || roomID <= 0 {
		writeJSON(
			w,
			http.StatusBadRequest,
			map[string]any{
				"error": "invalid room id",
			},
		)

		return
	}

	room, err := h.roomRepo.FindByID(
		r.Context(),
		roomID,
	)

	if errors.Is(err, repository.ErrRoomNotFound) {
		writeJSON(
			w,
			http.StatusNotFound,
			map[string]any{
				"error": "room not found",
			},
		)

		return
	}

	if err != nil {
		log.Println(
			"find room error:",
			err,
		)

		writeJSON(
			w,
			http.StatusInternalServerError,
			map[string]any{
				"error": "internal server error",
			},
		)

		return
	}

	if room.Type == model.RoomTypeDefault {
		writeJSON(
			w,
			http.StatusBadRequest,
			map[string]any{
				"error": "default room does not use memberships",
			},
		)

		return
	}

	allowed, err := h.roomRepo.UserCanAccess(
		r.Context(),
		roomID,
		currentUser.ID,
	)

	if err != nil {
		log.Println(
			"check room access error:",
			err,
		)

		writeJSON(
			w,
			http.StatusInternalServerError,
			map[string]any{
				"error": "internal server error",
			},
		)

		return
	}

	if !allowed {
		writeJSON(
			w,
			http.StatusForbidden,
			map[string]any{
				"error": "you do not have access to this room",
			},
		)

		return
	}

	members, err :=
		h.roomRepo.ListMembers(
			r.Context(),
			roomID,
		)

	if err != nil {
		log.Println(
			"list members error:",
			err,
		)

		writeJSON(
			w,
			http.StatusInternalServerError,
			map[string]any{
				"error": "internal server error",
			},
		)

		return
	}

	writeJSON(
		w,
		http.StatusOK,
		map[string]any{
			"data": members,
		},
	)
}

func (h *RoomController) RemoveMember(
	w http.ResponseWriter,
	r *http.Request,
) {
	currentUser, ok :=
		auth.GetAuthenticatedUser(r.Context())

	if !ok {
		writeJSON(
			w,
			http.StatusUnauthorized,
			map[string]any{
				"error": "unauthorized",
			},
		)

		return
	}

	roomID, err := strconv.ParseInt(
		r.PathValue("roomID"),
		10,
		64,
	)

	if err != nil || roomID <= 0 {
		writeJSON(
			w,
			http.StatusBadRequest,
			map[string]any{
				"error": "invalid room id",
			},
		)

		return
	}

	targetUserID, err := strconv.ParseInt(
		r.PathValue("userID"),
		10,
		64,
	)

	if err != nil || targetUserID <= 0 {
		writeJSON(
			w,
			http.StatusBadRequest,
			map[string]any{
				"error": "invalid user id",
			},
		)

		return
	}

	if targetUserID == currentUser.ID {
		writeJSON(
			w,
			http.StatusBadRequest,
			map[string]any{
				"error": "use leave group instead",
			},
		)

		return
	}

	room, err := h.roomRepo.FindByID(
		r.Context(),
		roomID,
	)

	if errors.Is(err, repository.ErrRoomNotFound) {
		writeJSON(
			w,
			http.StatusNotFound,
			map[string]any{
				"error": "room not found",
			},
		)

		return
	}

	if err != nil {
		writeJSON(
			w,
			http.StatusInternalServerError,
			map[string]any{
				"error": "internal server error",
			},
		)

		return
	}

	if room.Type == model.RoomTypeDefault {
		writeJSON(
			w,
			http.StatusBadRequest,
			map[string]any{
				"error": "default room does not use memberships",
			},
		)

		return
	}

	targetRole, err :=
		h.roomRepo.FindMemberRole(
			r.Context(),
			roomID,
			targetUserID,
		)

	if errors.Is(err, repository.ErrRoomMemberNotFound) {
		writeJSON(
			w,
			http.StatusNotFound,
			map[string]any{
				"error": "member not found",
			},
		)

		return
	}

	if err != nil {
		writeJSON(
			w,
			http.StatusInternalServerError,
			map[string]any{
				"error": "internal server error",
			},
		)

		return
	}

	/*
		Owner tidak boleh dihapus karena group
		nanti tidak punya owner.
	*/
	if targetRole == model.RoomMemberOwner {
		writeJSON(
			w,
			http.StatusConflict,
			map[string]any{
				"error": "room owner cannot be removed",
			},
		)

		return
	}

	/*
		System admin boleh manage seluruh group.

		Untuk user biasa:
		owner → remove admin/member
		admin → hanya remove member
	*/
	if currentUser.Role != "admin" {
		currentRole, err :=
			h.roomRepo.FindMemberRole(
				r.Context(),
				roomID,
				currentUser.ID,
			)

		if err != nil {
			writeJSON(
				w,
				http.StatusForbidden,
				map[string]any{
					"error": "you cannot manage this room",
				},
			)

			return
		}

		switch currentRole {
		case model.RoomMemberOwner:
			// allowed

		case model.RoomMemberAdmin:
			if targetRole != model.RoomMemberUser {
				writeJSON(
					w,
					http.StatusForbidden,
					map[string]any{
						"error": "room admin can only remove members",
					},
				)

				return
			}

		default:
			writeJSON(
				w,
				http.StatusForbidden,
				map[string]any{
					"error": "you cannot manage this room",
				},
			)

			return
		}
	}

	if err := h.roomRepo.RemoveMember(
		r.Context(),
		roomID,
		targetUserID,
	); err != nil {
		log.Println(
			"remove member error:",
			err,
		)

		writeJSON(
			w,
			http.StatusInternalServerError,
			map[string]any{
				"error": "internal server error",
			},
		)

		return
	}

	h.hub.KickUser(
		roomID,
		targetUserID,
	)

	w.WriteHeader(
		http.StatusNoContent,
	)
}

func (h *RoomController) Leave(
	w http.ResponseWriter,
	r *http.Request,
) {
	currentUser, ok :=
		auth.GetAuthenticatedUser(r.Context())

	if !ok {
		writeJSON(
			w,
			http.StatusUnauthorized,
			map[string]any{
				"error": "unauthorized",
			},
		)

		return
	}

	roomID, err := strconv.ParseInt(
		r.PathValue("roomID"),
		10,
		64,
	)

	if err != nil || roomID <= 0 {
		writeJSON(
			w,
			http.StatusBadRequest,
			map[string]any{
				"error": "invalid room id",
			},
		)

		return
	}

	room, err := h.roomRepo.FindByID(
		r.Context(),
		roomID,
	)

	if errors.Is(err, repository.ErrRoomNotFound) {
		writeJSON(
			w,
			http.StatusNotFound,
			map[string]any{
				"error": "room not found",
			},
		)

		return
	}

	if err != nil {
		writeJSON(
			w,
			http.StatusInternalServerError,
			map[string]any{
				"error": "internal server error",
			},
		)

		return
	}

	if room.Type == model.RoomTypeDefault {
		writeJSON(
			w,
			http.StatusBadRequest,
			map[string]any{
				"error": "cannot leave default room",
			},
		)

		return
	}

	role, err := h.roomRepo.FindMemberRole(
		r.Context(),
		roomID,
		currentUser.ID,
	)

	if errors.Is(err, repository.ErrRoomMemberNotFound) {
		writeJSON(
			w,
			http.StatusForbidden,
			map[string]any{
				"error": "you are not a member of this room",
			},
		)

		return
	}

	if err != nil {
		writeJSON(
			w,
			http.StatusInternalServerError,
			map[string]any{
				"error": "internal server error",
			},
		)

		return
	}

	if role == model.RoomMemberOwner {
		writeJSON(
			w,
			http.StatusConflict,
			map[string]any{
				"error": "room owner must transfer ownership before leaving",
			},
		)

		return
	}

	if err := h.roomRepo.RemoveMember(
		r.Context(),
		roomID,
		currentUser.ID,
	); err != nil {
		writeJSON(
			w,
			http.StatusInternalServerError,
			map[string]any{
				"error": "internal server error",
			},
		)

		return
	}

	h.hub.KickUser(
		roomID,
		currentUser.ID,
	)

	writeJSON(
		w,
		http.StatusOK,
		map[string]any{
			"message": "left room successfully",
		},
	)
}
