PORTNAME=	prek
PORTVERSION=	0.6.2
DISTVERSIONPREFIX=	v
CATEGORIES=	local devel

MAINTAINER=	none@FreeBSD.org
COMMENT=	Better pre-commit, re-engineered in Rust
WWW=		https://prek.j178.dev

LICENSE=	MIT

USES=		cargo

USE_GITHUB=	yes
GH_ACCOUNT=	j178

PLIST_FILES=	bin/${PORTNAME}

#error: found a virtual manifest at `/usr/obj/usr/ports/local/prek/work/prek-0.3.2/Cargo.toml` instead of a package manifest
CARGO_INSTALL_PATH=	crates/${PORTNAME}

CARGO_ENV+=	CARGO_PROFILE_RELEASE_DEBUG=0
CARGO_ENV+=	CARGO_PROFILE_RELEASE_OPT_LEVEL=z
CARGO_ENV+=	CARGO_PROFILE_RELEASE_STRIP=symbols

WITH_LTO=	yes
LTO_FLAGS=	-flto=full

#CARGO_ENV+=	"CFLAGS=${CFLAGS:N-O*}" # 0.5.7: 14,290,160 vs 14,239,664 with the following (due to cc-1.2.65->cc-1.8.0):
MAKE_ENV+=	AWS_LC_SYS_NO_JITTER_ENTROPY=1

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
