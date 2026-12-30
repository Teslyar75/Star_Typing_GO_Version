# Пакет для Fedora. Собирает scripts/build-rpm.sh: программа уже готова, здесь её только раскладывают.
%global debug_package %{nil}
%global __os_install_post %{nil}
%global _build_id_links none
%global _binary_payload w19.zstdio

Name:           star-typing
Version:        %{app_version}
Release:        1
Summary:        Слепая печать, языки, скорочтение и курсы
License:        LicenseRef-Star-Typing
URL:            https://github.com/Teslyar75/Star_Typing_GO_Version
AutoReqProv:    no
Requires:       xdg-utils, python3, python3-pip, ca-certificates, procps-ng, findutils, hicolor-icon-theme

%description
Star Typing — тренажёр слепой печати, иностранные языки, скорочтение и курсы.
Словари, уроки и база уже внутри, интернет нужен только для радио,
каталога книг, перевода и живых голосов.

%install
install -Dm755 %{app_files}/startyping-desktop %{buildroot}/usr/libexec/star-typing/startyping-desktop
install -Dm755 %{app_files}/star-typing %{buildroot}/usr/bin/star-typing
install -Dm644 %{app_files}/star-typing.desktop %{buildroot}/usr/share/applications/star-typing.desktop
install -Dm644 %{app_files}/star-typing.png %{buildroot}/usr/share/icons/hicolor/256x256/apps/star-typing.png

%files
%dir /usr/libexec/star-typing
/usr/libexec/star-typing/startyping-desktop
/usr/bin/star-typing
/usr/share/applications/star-typing.desktop
/usr/share/icons/hicolor/256x256/apps/star-typing.png
