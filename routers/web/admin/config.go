// Copyright 2014 The Gogs Authors. All rights reserved.
// Copyright 2019 The Gitea Authors. All rights reserved.
// SPDX-License-Identifier: MIT

package admin

import (
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"

	system_model "gitea.dev/models/system"
	"gitea.dev/modules/cache"
	"gitea.dev/modules/git"
	"gitea.dev/modules/json"
	"gitea.dev/modules/log"
	"gitea.dev/modules/setting"
	"gitea.dev/modules/setting/config"
	"gitea.dev/modules/templates"
	"gitea.dev/modules/typesniffer"
	"gitea.dev/modules/util"
	"gitea.dev/modules/web"
	"gitea.dev/services/context"
	"gitea.dev/services/forms"
	"gitea.dev/services/mailer"

	"gitea.com/go-chi/session"
	ini "gopkg.in/ini.v1"
)

const (
	tplConfig         templates.TplName = "admin/config"
	tplConfigSettings templates.TplName = "admin/config_settings/config_settings"
	tplConfigFile     templates.TplName = "admin/config_file"
	tplAppearance     templates.TplName = "admin/appearance"
)

// SendTestMail send test mail to confirm mail service is OK
func SendTestMail(ctx *context.Context) {
	email := ctx.FormString("email")
	// Send a test email to the user's email address and redirect back to Config
	if err := mailer.SendTestMail(email); err != nil {
		ctx.Flash.Error(ctx.Tr("admin.config.test_mail_failed", email, err))
	} else {
		ctx.Flash.Info(ctx.Tr("admin.config.test_mail_sent", email))
	}

	ctx.Redirect(setting.AppSubURL + "/-/admin/config")
}

// TestCache test the cache settings
func TestCache(ctx *context.Context) {
	elapsed, err := cache.Test()
	if err != nil {
		ctx.Flash.Error(ctx.Tr("admin.config.cache_test_failed", err))
	} else {
		if elapsed > cache.SlowCacheThreshold {
			ctx.Flash.Warning(ctx.Tr("admin.config.cache_test_slow", elapsed))
		} else {
			ctx.Flash.Info(ctx.Tr("admin.config.cache_test_succeeded", elapsed))
		}
	}

	ctx.Redirect(setting.AppSubURL + "/-/admin/config")
}

// Config show admin config page
func Config(ctx *context.Context) {
	ctx.Data["Title"] = ctx.Tr("admin.config_summary")
	ctx.Data["PageIsAdminConfig"] = true
	ctx.Data["PageIsAdminConfigSummary"] = true

	ctx.Data["CustomConf"] = setting.CustomConf
	ctx.Data["AppBuiltWith"] = setting.AppBuiltWith
	ctx.Data["RunUser"] = setting.RunUser
	ctx.Data["RunMode"] = util.ToTitleCase(setting.RunMode)
	ctx.Data["GitVersion"] = git.DefaultFeatures().VersionInfo()

	ctx.Data["AppDataPath"] = setting.AppDataPath
	ctx.Data["RepoRootPath"] = setting.RepoRootPath
	ctx.Data["CustomRootPath"] = setting.CustomPath
	ctx.Data["LogRootPath"] = setting.Log.RootPath
	ctx.Data["ScriptType"] = setting.ScriptType
	ctx.Data["ReverseProxyAuthUser"] = setting.ReverseProxyAuthUser
	ctx.Data["ReverseProxyAuthEmail"] = setting.ReverseProxyAuthEmail

	ctx.Data["SSH"] = setting.SSH
	ctx.Data["LFS"] = setting.LFS

	ctx.Data["Service"] = setting.Service
	ctx.Data["DbCfg"] = setting.Database
	ctx.Data["Webhook"] = setting.Webhook
	ctx.Data["MailerEnabled"] = false
	if setting.MailService != nil {
		ctx.Data["MailerEnabled"] = true
		ctx.Data["Mailer"] = setting.MailService
	}

	ctx.Data["CacheAdapter"] = setting.CacheService.Adapter
	ctx.Data["CacheInterval"] = setting.CacheService.Interval
	ctx.Data["CacheItemTTL"] = setting.CacheService.TTL

	sessionCfg := setting.SessionConfig
	if sessionCfg.Provider == "VirtualSession" {
		var realSession session.Options
		if err := json.Unmarshal([]byte(sessionCfg.ProviderConfig), &realSession); err != nil {
			log.Error("Unable to unmarshall session config for virtual provider config: %s\nError: %v", sessionCfg.ProviderConfig, err)
		}
		sessionCfg.Provider = realSession.Provider
		sessionCfg.ProviderConfig = realSession.ProviderConfig
		sessionCfg.CookieName = realSession.CookieName
		sessionCfg.CookiePath = realSession.CookiePath
		sessionCfg.Gclifetime = realSession.Gclifetime
		sessionCfg.Maxlifetime = realSession.Maxlifetime
		sessionCfg.Secure = realSession.Secure
		sessionCfg.Domain = realSession.Domain
	}
	sessionCfg.ProviderConfig = ""
	ctx.Data["SessionConfig"] = sessionCfg

	ctx.Data["Git"] = setting.Git
	ctx.Data["AccessLogTemplate"] = setting.Log.AccessLogTemplate
	ctx.Data["LogSQL"] = setting.Database.LogSQL

	ctx.Data["Loggers"] = log.GetManager().DumpLoggers()
	config.GetDynGetter().InvalidateCache()
	prepareStartupProblemsAlert(ctx)

	ctx.HTML(http.StatusOK, tplConfig)
}

func ConfigSettings(ctx *context.Context) {
	ctx.Data["Title"] = ctx.Tr("admin.config_settings")
	ctx.Data["PageIsAdminConfig"] = true
	ctx.Data["PageIsAdminConfigSettings"] = true
	ctx.HTML(http.StatusOK, tplConfigSettings)
}

func validateConfigKeyValue(dynKey, input string) error {
	opt := config.GetConfigOption(dynKey)
	if opt == nil {
		return util.NewInvalidArgumentErrorf("unknown config key: %s", dynKey)
	}

	const limit = 64 * 1024
	if len(input) > limit {
		return util.NewInvalidArgumentErrorf("value length exceeds limit of %d", limit)
	}

	if !json.Valid([]byte(input)) {
		return util.NewInvalidArgumentErrorf("invalid json value for key: %s", dynKey)
	}
	return nil
}

func ChangeConfig(ctx *context.Context) {
	_ = ctx.Req.ParseForm()
	configKeys := ctx.Req.Form["key"]
	configValues := ctx.Req.Form["value"]
	configSettings := map[string]string{}
loop:
	for i, key := range configKeys {
		if i >= len(configValues) {
			ctx.JSONError(ctx.Tr("admin.config.set_setting_failed", key))
			break loop
		}
		value := configValues[i]

		err := validateConfigKeyValue(key, value)
		if err != nil {
			if errors.Is(err, util.ErrInvalidArgument) {
				ctx.JSONError(err.Error())
			} else {
				ctx.JSONError(ctx.Tr("admin.config.set_setting_failed", key))
			}
			break loop
		}
		configSettings[key] = value
	}
	if ctx.Written() {
		return
	}
	if err := system_model.SetSettings(ctx, configSettings); err != nil {
		ctx.ServerError("SetSettings", err)
		return
	}
	config.GetDynGetter().InvalidateCache()
	ctx.JSONOK()
}

func ConfigFile(ctx *context.Context) {
	ctx.Data["Title"] = ctx.Tr("admin.config_file")
	ctx.Data["PageIsAdminConfig"] = true
	ctx.Data["PageIsAdminConfigFile"] = true
	ctx.Data["ConfigFilePath"] = setting.CustomConf

	content, err := os.ReadFile(setting.CustomConf)
	if err != nil {
		ctx.ServerError("ReadConfigFile", err)
		return
	}
	ctx.Data["ConfigFileContent"] = string(content)

	ctx.HTML(http.StatusOK, tplConfigFile)
}

func ConfigFilePost(ctx *context.Context) {
	form := web.GetForm(ctx).(*forms.AdminEditConfigFileForm)

	if err := validateINIContent(form.Content); err != nil {
		ctx.Flash.Error(ctx.Tr("admin.config_file.invalid_ini", err))
		ctx.Data["Title"] = ctx.Tr("admin.config_file")
		ctx.Data["PageIsAdminConfig"] = true
		ctx.Data["PageIsAdminConfigFile"] = true
		ctx.Data["ConfigFilePath"] = setting.CustomConf
		ctx.Data["ConfigFileContent"] = form.Content
		ctx.HTML(http.StatusOK, tplConfigFile)
		return
	}

	if err := os.WriteFile(setting.CustomConf, []byte(form.Content), 0o600); err != nil {
		ctx.ServerError("WriteConfigFile", err)
		return
	}

	ctx.Flash.Info(ctx.Tr("admin.config_file.saved"))
	ctx.Redirect(setting.AppSubURL + "/-/admin/config/file")
}

func validateINIContent(content string) error {
	cfg := ini.Empty()
	if err := cfg.Append([]byte(content)); err != nil {
		return err
	}
	return nil
}

func Appearance(ctx *context.Context) {
	ctx.Data["Title"] = ctx.Tr("admin.appearance")
	ctx.Data["PageIsAdminConfig"] = true
	ctx.Data["PageIsAdminAppearance"] = true

	customLogoPath := filepath.Join(setting.CustomPath, "public", "img", "logo.svg")
	customFaviconPath := filepath.Join(setting.CustomPath, "public", "img", "favicon.svg")

	if _, err := os.Stat(customLogoPath); err == nil {
		ctx.Data["HasCustomLogo"] = true
	}
	if _, err := os.Stat(customFaviconPath); err == nil {
		ctx.Data["HasCustomFavicon"] = true
	}

	ctx.HTML(http.StatusOK, tplAppearance)
}

func AppearanceLogoPost(ctx *context.Context) {
	form := web.GetForm(ctx).(*forms.AdminAppearanceLogoForm)

	if form.Logo == nil {
		ctx.Flash.Error(ctx.Tr("admin.appearance.no_file"))
		ctx.Redirect(setting.AppSubURL + "/-/admin/appearance")
		return
	}

	fr, err := form.Logo.Open()
	if err != nil {
		ctx.ServerError("LogoOpen", err)
		return
	}
	defer fr.Close()

	data, err := io.ReadAll(fr)
	if err != nil {
		ctx.ServerError("LogoRead", err)
		return
	}

	if err := saveAppearanceAsset("logo", data, form.Logo.Filename); err != nil {
		ctx.Flash.Error(err.Error())
		ctx.Redirect(setting.AppSubURL + "/-/admin/appearance")
		return
	}

	ctx.Flash.Info(ctx.Tr("admin.appearance.logo_uploaded"))
	ctx.Redirect(setting.AppSubURL + "/-/admin/appearance")
}

func AppearanceFaviconPost(ctx *context.Context) {
	form := web.GetForm(ctx).(*forms.AdminAppearanceFaviconForm)

	if form.Favicon == nil {
		ctx.Flash.Error(ctx.Tr("admin.appearance.no_file"))
		ctx.Redirect(setting.AppSubURL + "/-/admin/appearance")
		return
	}

	fr, err := form.Favicon.Open()
	if err != nil {
		ctx.ServerError("FaviconOpen", err)
		return
	}
	defer fr.Close()

	data, err := io.ReadAll(fr)
	if err != nil {
		ctx.ServerError("FaviconRead", err)
		return
	}

	if err := saveAppearanceAsset("favicon", data, form.Favicon.Filename); err != nil {
		ctx.Flash.Error(err.Error())
		ctx.Redirect(setting.AppSubURL + "/-/admin/appearance")
		return
	}

	ctx.Flash.Info(ctx.Tr("admin.appearance.favicon_uploaded"))
	ctx.Redirect(setting.AppSubURL + "/-/admin/appearance")
}

func AppearanceResetPost(ctx *context.Context) {
	assetType := ctx.FormString("type")

	var paths []string
	switch assetType {
	case "logo":
		paths = []string{
			filepath.Join(setting.CustomPath, "public", "img", "logo.svg"),
			filepath.Join(setting.CustomPath, "public", "img", "logo.png"),
		}
	case "favicon":
		paths = []string{
			filepath.Join(setting.CustomPath, "public", "img", "favicon.svg"),
			filepath.Join(setting.CustomPath, "public", "img", "favicon.png"),
		}
	case "all":
		paths = []string{
			filepath.Join(setting.CustomPath, "public", "img", "logo.svg"),
			filepath.Join(setting.CustomPath, "public", "img", "logo.png"),
			filepath.Join(setting.CustomPath, "public", "img", "favicon.svg"),
			filepath.Join(setting.CustomPath, "public", "img", "favicon.png"),
		}
	default:
		ctx.Flash.Error(ctx.Tr("admin.appearance.invalid_type"))
		ctx.Redirect(setting.AppSubURL + "/-/admin/appearance")
		return
	}

	for _, p := range paths {
		os.Remove(p)
	}

	ctx.Flash.Info(ctx.Tr("admin.appearance.reset_success"))
	ctx.Redirect(setting.AppSubURL + "/-/admin/appearance")
}

const maxAppearanceFileSize = 2 * 1024 * 1024

var allowedImageExts = map[string]string{
	".svg": ".svg",
	".png": ".png",
}

func saveAppearanceAsset(name string, data []byte, filename string) error {
	imgDir := filepath.Join(setting.CustomPath, "public", "img")
	if err := os.MkdirAll(imgDir, os.ModePerm); err != nil {
		return fmt.Errorf("failed to create directory: %w", err)
	}

	if len(data) > maxAppearanceFileSize {
		return errors.New("file size exceeds 2MB limit")
	}

	st := typesniffer.DetectContentType(data)
	if !st.IsImage() {
		return errors.New("uploaded file is not a valid image")
	}

	ext := strings.ToLower(filepath.Ext(filename))
	targetExt, ok := allowedImageExts[ext]
	if !ok {
		targetExt = ".svg"
	}

	savePath := filepath.Join(imgDir, name+targetExt)
	if err := os.WriteFile(savePath, data, 0o644); err != nil {
		return fmt.Errorf("failed to save file: %w", err)
	}

	return nil
}
