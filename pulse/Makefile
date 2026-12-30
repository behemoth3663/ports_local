PORTNAME=	pulse
PORTVERSION=	1.2.4
DISTVERSIONPREFIX=	v
CATEGORIES=	local devel

MAINTAINER=	none@FreeBSD.org
COMMENT=	Fast, offline static analyzer and Quality Gate for AI assets
WWW=		https://github.com/${GH_ACCOUNT}/${GH_PROJECT}

LICENSE=	APACHE20

USES=		cargo

USE_GITHUB=	yes
GH_ACCOUNT=	SamueleMoscatelli

PLIST_FILES=	bin/${PORTNAME}

CARGO_INSTALL_PATH=	crates/pulse-cli

CARGO_ENV+=	CARGO_PROFILE_RELEASE_DEBUG=0
CARGO_ENV+=	CARGO_PROFILE_RELEASE_OPT_LEVEL=z
CARGO_ENV+=	CARGO_PROFILE_RELEASE_STRIP=symbols

WITH_LTO=	yes
LTO_FLAGS=	-flto=full

FETCH_ENV=	HTTP_USER_AGENT='Mozilla/5.0 (X11; Linux x86_64; rv:${FIREFOX_VERSION_CMD:sh}) Gecko/20100101 Firefox/${FIREFOX_VERSION_CMD:sh}'

post-install: .PHONY
	${STRIP_CMD} ${STAGEDIR}${PREFIX}/${PLIST_FILES:Mbin/*}

#https://www.freebsd.org/doc/en_US.ISO8859-1/books/porters-handbook/building.html#using-cargo
deps: .PHONY
	${RM} Makefile.crates
	( ${MAKE} -C ${.CURDIR} makesum )
	( set -o pipefail && ${MAKE} -C ${.CURDIR} cargo-crates | ${GREP} --extended-regexp --invert-match '^=' > ${.CURDIR}/Makefile.crates )
	( ${MAKE} -C ${.CURDIR} FETCH_ENV="${FETCH_ENV}" makesum )

.sinclude "${.CURDIR}/Makefile.crates"
.include <bsd.port.pre.mk>

FIREFOX_VERSION_CMD=	${PKG_QUERY} --evaluate %n=firefox %v | ${SED} -r 's/^([0-9]+\.[0-9]+).*/\1/'

.include <bsd.port.post.mk>
