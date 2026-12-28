include $(TOPDIR)/rules.mk

PKG_NAME:=yumebox-dashboard
YUME_DIST:=$(realpath $(CURDIR))/../dist
include $(YUME_DIST)/version.mk
PKG_LICENSE:=AGPL-3.0-only

include $(INCLUDE_DIR)/package.mk

define Package/yumebox-dashboard
  SECTION:=net
  CATEGORY:=Network
  TITLE:=YumeBox Web dashboard
  PKGARCH:=all
endef

define Build/Compile
	test -s "$(YUME_DIST)/web/index.html"
endef

define Package/yumebox-dashboard/install
	$(INSTALL_DIR) $(1)/www/yumebox $(1)/usr/share/yumebox/licenses
	$(INSTALL_DATA) $(YUME_DIST)/licenses/*.txt $(1)/usr/share/yumebox/licenses/
	$(INSTALL_DATA) $(YUME_DIST)/web/index.html $(YUME_DIST)/web/icon.png \
		$(YUME_DIST)/web/wasm_exec.js $(YUME_DIST)/web/*.wasm.gz $(1)/www/yumebox/
	$(INSTALL_DIR) $(1)/www/yumebox/assets
	$(INSTALL_DATA) $(YUME_DIST)/web/assets/* $(1)/www/yumebox/assets/
endef

$(eval $(call BuildPackage,yumebox-dashboard))
