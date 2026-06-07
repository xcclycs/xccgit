// Copyright 2014 The Gogs Authors. All rights reserved.
// SPDX-License-Identifier: MIT

package forms

import (
	"mime/multipart"
	"net/http"

	"gitea.dev/modules/structs"
	"gitea.dev/modules/web/middleware"
	"gitea.dev/services/context"

	"gitea.com/go-chi/binding"
)

// AdminCreateUserForm form for admin to create user
type AdminCreateUserForm struct {
	LoginType          string `binding:"Required"`
	LoginName          string
	UserName           string `binding:"Required;Username;MaxSize(40)"`
	Email              string `binding:"Required;Email;MaxSize(254)"`
	Password           string `binding:"MaxSize(255)"`
	SendNotify         bool
	MustChangePassword bool
	Visibility         structs.VisibleType
}

// AdminCreateBadgeForm form for admin to create badge
type AdminCreateBadgeForm struct {
	Slug        string `binding:"Required;BadgeSlug" locale:"admin.badges.slug"`
	Description string `binding:"Required" locale:"admin.badges.description"`
	ImageURL    string `binding:"ValidUrl" locale:"admin.badges.image_url"`
}

// AdminEditBadgeForm form for admin to edit badge
type AdminEditBadgeForm struct {
	Description string `binding:"Required" locale:"admin.badges.description"`
	ImageURL    string `binding:"ValidUrl" locale:"admin.badges.image_url"`
}

// Validate validates form fields
func (f *AdminCreateBadgeForm) Validate(req *http.Request, errs binding.Errors) binding.Errors {
	ctx := context.GetValidateContext(req)
	return middleware.Validate(errs, ctx.Data, f, ctx.Locale)
}

// Validate validates form fields
func (f *AdminEditBadgeForm) Validate(req *http.Request, errs binding.Errors) binding.Errors {
	ctx := context.GetValidateContext(req)
	return middleware.Validate(errs, ctx.Data, f, ctx.Locale)
}

// Validate validates form fields
func (f *AdminCreateUserForm) Validate(req *http.Request, errs binding.Errors) binding.Errors {
	ctx := context.GetValidateContext(req)
	return middleware.Validate(errs, ctx.Data, f, ctx.Locale)
}

// AdminEditUserForm form for admin to create user
type AdminEditUserForm struct {
	LoginType               string `binding:"Required"`
	UserName                string `binding:"Username;MaxSize(40)"`
	LoginName               string
	FullName                string `binding:"MaxSize(100)"`
	Email                   string `binding:"Required;Email;MaxSize(254)"`
	Password                string `binding:"MaxSize(255)"`
	Website                 string `binding:"ValidUrl;MaxSize(255)"`
	Location                string `binding:"MaxSize(50)"`
	Language                string `binding:"MaxSize(5)"`
	MaxRepoCreation         int
	Active                  bool
	Admin                   bool
	Restricted              bool
	AllowGitHook            bool
	AllowImportLocal        bool
	AllowCreateOrganization bool
	ProhibitLogin           bool
	Reset2FA                bool `form:"reset_2fa"`
	Visibility              structs.VisibleType
}

// Validate validates form fields
func (f *AdminEditUserForm) Validate(req *http.Request, errs binding.Errors) binding.Errors {
	ctx := context.GetValidateContext(req)
	return middleware.Validate(errs, ctx.Data, f, ctx.Locale)
}

// AdminDashboardForm form for admin dashboard operations
type AdminDashboardForm struct {
	Op   string `binding:"required"`
	From string
}

// Validate validates form fields
func (f *AdminDashboardForm) Validate(req *http.Request, errs binding.Errors) binding.Errors {
	ctx := context.GetValidateContext(req)
	return middleware.Validate(errs, ctx.Data, f, ctx.Locale)
}

// AdminEditConfigFileForm form for editing app.ini
type AdminEditConfigFileForm struct {
	Content string `binding:"Required"`
}

// AdminAppearanceLogoForm form for uploading logo
type AdminAppearanceLogoForm struct {
	Logo *multipart.FileHeader
}

// AdminAppearanceFaviconForm form for uploading favicon
type AdminAppearanceFaviconForm struct {
	Favicon *multipart.FileHeader
}

// RunnerDeployForm form for deploying a runner
type RunnerDeployForm struct {
	InstanceURL   string `binding:"Required"`
	ContainerName string `binding:"Required"`
	Labels        string
}

// AIAPISettingForm form for AI API settings
type AIAPISettingForm struct {
	Name     string `binding:"Required"`
	Provider string `binding:"Required"`
	BaseURL  string
	APIKey   string `binding:"Required"`
	Model    string
	Enabled  bool
	Priority int
}

// AIPresetForm form for AI presets
type AIPresetForm struct {
	Name          string `binding:"Required"`
	Description   string
	Image         string `binding:"Required"`
	ContainerPort int
	EnvVars       string
	Cmd           string
}

// AIInstanceForm form for creating AI instances
type AIInstanceForm struct {
	Name          string `binding:"Required"`
	Image         string `binding:"Required"`
	RepoID        int64
	Branch        string
	ContainerPort int
	UsePreset     bool
	PresetName    string
	EnvVars       string
	Cmd           string
}
