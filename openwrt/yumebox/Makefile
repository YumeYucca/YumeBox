include $(TOPDIR)/rules.mk

PKG_NAME:=yumebox
PKG_VERSION:=1.0.0
PKG_RELEASE:=2
PKG_LICENSE:=AGPL-3.0-only GPL-3.0-only

include $(INCLUDE_DIR)/package.mk

# The feed contains the cross-built core and the same MyGo site as Pages.
YUME_DIST:=$(realpath $(CURDIR))/../dist

define Package/yumebox
  SECTION:=net
  CATEGORY:=Network
  TITLE:=YumeBox router service and dashboard
  URL:=https://github.com/YumeYucca/YumeBox
  DEPENDS:=+ca-bundle +curl +firewall4 +ip-full +kmod-inet-diag +kmod-tun +kmod-nft-tproxy
endef

define Package/yumebox/conffiles
/etc/config/yumebox
endef

define Build/Compile
	test -s "$(YUME_DIST)/bin/mihomo"
	test -s "$(YUME_DIST)/web/index.html"
endef

define Package/yumebox/install
	$(INSTALL_DIR) $(1)/etc/config $(1)/etc/init.d $(1)/etc/yumebox
	chmod 0700 $(1)/etc/yumebox
	$(INSTALL_CONF) ./files/yumebox.conf $(1)/etc/config/yumebox
	$(INSTALL_BIN) ./files/yumebox.init $(1)/etc/init.d/yumebox
	$(INSTALL_DIR) $(1)/lib/upgrade/keep.d
	$(INSTALL_DATA) ./files/yumebox.keep $(1)/lib/upgrade/keep.d/yumebox
	$(INSTALL_DIR) $(1)/usr/libexec/yumebox $(1)/usr/share/yumebox $(1)/www/yumebox
	$(INSTALL_BIN) $(YUME_DIST)/bin/mihomo $(1)/usr/libexec/yumebox/mihomo
	$(INSTALL_DIR) $(1)/usr/share/yumebox/licenses
	$(INSTALL_DATA) $(YUME_DIST)/bin/licenses/* $(1)/usr/share/yumebox/licenses/
	$(INSTALL_DATA) ./files/profile.yq $(1)/usr/share/yumebox/profile.yq
	$(INSTALL_DATA) $(YUME_DIST)/web/index.html $(YUME_DIST)/web/icon.png \
		$(YUME_DIST)/web/wasm_exec.js $(YUME_DIST)/web/*.wasm $(1)/www/yumebox/
	# uhttpd versions without a WASM MIME mapping cannot stream compilation.
	$(SED) 's/WebAssembly.instantiateStreaming(fetch(\("[^"]*"\)), go.importObject)/fetch(\1).then(r => r.arrayBuffer()).then(b => WebAssembly.instantiate(b, go.importObject))/' $(1)/www/yumebox/index.html
endef

$(eval $(call BuildPackage,yumebox))
