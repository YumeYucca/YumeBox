include $(TOPDIR)/rules.mk

PKG_NAME:=yumebox-kernel
YUME_DIST:=$(realpath $(CURDIR))/../dist
include $(YUME_DIST)/version.mk
PKG_LICENSE:=GPL-3.0-only AND AGPL-3.0-or-later

include $(INCLUDE_DIR)/package.mk

YUME_BIN:=$(YUME_DIST)/bin/$(YUME_CORE)

define Package/yumebox-kernel
  SECTION:=net
  CATEGORY:=Network
  TITLE:=YumeBox proxy kernel (Mihomo Alpha) and override engine
  URL:=https://github.com/MetaCubeX/mihomo
  PROVIDES:=yumebox-mihomo-alpha
  CONFLICTS:=yumebox-mihomo-alpha
  DEPENDS:=+ca-bundle +ip-full +firewall4 +kmod-inet-diag +kmod-tun +kmod-nft-tproxy
endef

define Build/Compile
	test -n "$(filter $(ARCH_PACKAGES),$(YUME_ARCHES))"
	test -s "$(YUME_BIN)/mihomo"
	test -s "$(YUME_BIN)/yumebox-override"
endef

define Package/yumebox-kernel/install
	$(INSTALL_DIR) $(1)/usr/libexec/yumebox $(1)/usr/share/yumebox/licenses
	$(INSTALL_BIN) $(YUME_BIN)/mihomo $(1)/usr/libexec/yumebox/mihomo-alpha
	$(INSTALL_BIN) $(YUME_BIN)/yumebox-override $(1)/usr/libexec/yumebox/yumebox-override
	$(INSTALL_DATA) $(YUME_BIN)/licenses/Mihomo.txt $(1)/usr/share/yumebox/licenses/
endef

$(eval $(call BuildPackage,yumebox-kernel))

# The 24.10 SDK omits Replaces. opkg needs it alongside Conflicts to transfer file ownership.
ifeq ($(CONFIG_USE_APK),)
Package/yumebox-kernel/CONTROL := $(Package/yumebox-kernel/CONTROL)$(newline)Replaces: yumebox-mihomo-alpha
endif
