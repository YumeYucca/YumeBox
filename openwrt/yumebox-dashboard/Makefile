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
		$(YUME_DIST)/web/wasm_exec.js $(YUME_DIST)/web/*.wasm $(1)/www/yumebox/
	# uhttpd versions without a WASM MIME mapping cannot stream compilation.
	$(SED) 's/WebAssembly.instantiateStreaming(fetch(\("[^"]*"\)), go.importObject)/fetch(\1).then(r => r.arrayBuffer()).then(b => WebAssembly.instantiate(b, go.importObject))/' $(1)/www/yumebox/index.html
endef

$(eval $(call BuildPackage,yumebox-dashboard))
