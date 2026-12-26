include $(TOPDIR)/rules.mk

LUCI_TITLE:=LuCI support for YumeBox
LUCI_DEPENDS:=+luci-base +rpcd-mod-file +cgi-io +yumebox +yumebox-dashboard
LUCI_PKGARCH:=all
include $(realpath $(CURDIR))/../dist/version.mk
PKG_LICENSE:=AGPL-3.0-only

include $(TOPDIR)/feeds/luci/luci.mk

# call BuildPackage - OpenWrt buildroot signature
