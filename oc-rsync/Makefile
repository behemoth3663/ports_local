PORTNAME=	rsync
PORTVERSION=	0.6.4
DISTVERSIONPREFIX=	v
PORTREVISION=	1
CATEGORIES=	local net
PKGNAMEPREFIX=	oc-

MAINTAINER=	none@FreeBSD.org
COMMENT=	Classic rsync re-implementation in pure Rust
WWW=		https://github.com/${GH_ACCOUNT}/${GH_PROJECT}

LICENSE=	GPLv3

USES=		cargo pkgconfig ssl llvm:23

USE_GITHUB=	yes
GH_ACCOUNT=	oferchen

PLIST_FILES=	bin/${PKGNAMEPREFIX}${PORTNAME}

XARCH=		${ARCH:S/amd64/x86_64/:tu}

MAKE_ENV+=	${XARCH}_UNKNOWN_FREEBSD_OPENSSL_INCLUDE_DIR=${OPENSSLINC}
MAKE_ENV+=	${XARCH}_UNKNOWN_FREEBSD_OPENSSL_LIB_DIR=${OPENSSLLIB}
MAKE_ENV+=	CARGO_WORKSPACE_DIR=${WRKSRC}

CARGO_ENV+=	CARGO_PROFILE_RELEASE_DEBUG=0
CARGO_ENV+=	CARGO_PROFILE_RELEASE_OPT_LEVEL=z
CARGO_ENV+=	CARGO_PROFILE_RELEASE_STRIP=symbols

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
