// Package controllers defines HTTP handlers for the survey module.
package controllers

import (
	"github.com/go-chi/chi/v5"
	"ora-erp/kernel"
)

// Handlers holds references to kernel services and CRUD helpers.
type Handlers struct {
	svc  kernel.ModuleServices
	crud *kernel.CRUD
}

// NewHandlers creates a new Handlers instance.
func NewHandlers(svc kernel.ModuleServices) *Handlers {
	return &Handlers{svc: svc, crud: kernel.NewCRUD(svc.DB)}
}

// RegisterRoutes mounts all survey routes on the given router.
func (h *Handlers) RegisterRoutes(r chi.Router) {
	// Surveys — full CRUD
	h.crud.RegisterCRUDRoutes(r, "/surveys", "surveys",
		"id,title,state,scoring_type,certification")

	// Questions — full CRUD
	h.crud.RegisterCRUDRoutes(r, "/questions", "survey_questions",
		"id,survey_id,title,question_type,sequence")

	// Question Answers — list, create, update, delete
	r.Get("/answers", h.crud.List("survey_question_answers",
		"id,question_id,value"))
	r.Post("/answers", h.crud.Create("survey_question_answers"))
	r.Put("/answers/{id}", h.crud.Update("survey_question_answers"))
	r.Delete("/answers/{id}", h.crud.Delete("survey_question_answers"))

	// User Inputs — list, create, get
	r.Get("/inputs", h.crud.List("survey_user_inputs",
		"id,survey_id,partner_id,state,scoring_total"))
	r.Post("/inputs", h.crud.Create("survey_user_inputs"))
	r.Get("/inputs/{id}", h.crud.Get("survey_user_inputs"))

	// User Input Lines — list, create
	r.Get("/input-lines", h.crud.List("survey_user_input_lines",
		"id,user_input_id,question_id,answer_type"))
	r.Post("/input-lines", h.crud.Create("survey_user_input_lines"))
}
