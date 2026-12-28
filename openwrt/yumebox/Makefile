include $(TOPDIR)/rules.mk

PKG_NAME:=yumebox
YUME_DIST:=$(realpath $(CURDIR))/../dist
include $(YUME_DIST)/version.mk
PKG_LICENSE:=AGPL-3.0-only

include $(INCLUDE_DIR)/package.mk

define Package/yumebox
  SECTION:=net
  CATEGORY:=Network
  TITLE:=YumeBox router service
  PKGARCH:=all
  URL:=https://github.com/YumeYucca/YumeBox
  DEPENDS:=+yumebox-mihomo-alpha +curl
endef

define Package/yumebox/conffiles
/etc/config/yumebox
endef

define Build/Compile
endef

define Package/yumebox/install
	$(INSTALL_DIR) $(1)/etc/config $(1)/etc/init.d $(1)/etc/yumebox
	chmod 0700 $(1)/etc/yumebox
	$(INSTALL_CONF) ./files/yumebox.conf $(1)/etc/config/yumebox
	$(INSTALL_BIN) ./files/yumebox.init $(1)/etc/init.d/yumebox
	$(INSTALL_DIR) $(1)/etc/uci-defaults
	$(INSTALL_BIN) ./files/90-yumebox-network $(1)/etc/uci-defaults/90-yumebox-network
	$(INSTALL_DIR) $(1)/usr/libexec/yumebox
	$(INSTALL_BIN) ./files/transparent.sh $(1)/usr/libexec/yumebox/transparent
	$(INSTALL_DIR) $(1)/usr/bin
	$(INSTALL_BIN) ./files/yumebox-update $(1)/usr/bin/yumebox-update
	$(INSTALL_DIR) $(1)/lib/upgrade/keep.d
	$(INSTALL_DATA) ./files/yumebox.keep $(1)/lib/upgrade/keep.d/yumebox
	$(INSTALL_DIR) $(1)/usr/share/yumebox/licenses
	$(INSTALL_DIR) $(1)/usr/share/yumebox/overrides/builtin
	$(INSTALL_DATA) $(YUME_DIST)/overrides/builtin/* $(1)/usr/share/yumebox/overrides/builtin/
	$(INSTALL_DATA) $(YUME_DIST)/overrides/prelude.js $(1)/usr/share/yumebox/overrides/
	$(INSTALL_DATA) $(YUME_DIST)/licenses/LICENSE $(1)/usr/share/yumebox/licenses/
endef

$(eval $(call BuildPackage,yumebox))
