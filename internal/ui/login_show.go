// SPDX-FileCopyrightText: Copyright The Miniflux Authors. All rights reserved.
// SPDX-License-Identifier: Apache-2.0

package ui // import "miniflux.app/v2/internal/ui"

import (
	"net/http"

	"miniflux.app/v2/internal/config"
	"miniflux.app/v2/internal/http/request"
	"miniflux.app/v2/internal/http/response"
	"miniflux.app/v2/internal/ui/view"
)

func (h *handler) showLoginPage(w http.ResponseWriter, r *http.Request) {
	if request.IsAuthenticated(r) {
		user, err := h.store.UserByID(request.UserID(r))
		if err != nil {
			response.HTMLServerError(w, r, err)
			return
		}

		response.HTMLRedirect(w, r, h.basePath+"/"+user.DefaultHomePage)
		return
	}

	// Auto-redirect to OIDC if enabled and no explicit opt-out.
	oauth2Provider := config.Opts.OAuth2Provider()
	if oauth2Provider == "oidc" && r.URL.Query().Get("autologin") != "false" {
		response.HTMLRedirect(w, r, h.routePath("/oauth2/%s/redirect", "oidc"))
		return
	}

	view := view.New(h.tpl, r)
	redirectURL := request.QueryStringParam(r, "redirect_url", "")
	view.Set("redirectURL", redirectURL)
	response.HTML(w, r, view.Render("login"))
}
