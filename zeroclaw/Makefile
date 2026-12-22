PORTNAME=	zeroclaw
DISTVERSIONPREFIX=	v
DISTVERSION=	0.9.1
CATEGORIES=	local misc
PKGNAMESUFFIX=	-local

MAINTAINER=	jperlow@gmail.com
COMMENT=	Fast, small AI assistant and agent CLI written in Rust
WWW=		https://github.com/zeroclaw-labs/zeroclaw

LICENSE=	APACHE20 MIT
LICENSE_COMB=	dual
LICENSE_FILE_APACHE20=	${WRKSRC}/LICENSE-APACHE
LICENSE_FILE_MIT=	${WRKSRC}/LICENSE-MIT

NOT_FOR_ARCHS=		armv6 armv7 i386 powerpc
NOT_FOR_ARCHS_REASON=	64-bit only: the release build exceeds 32-bit rustc address space

USES=		cargo
USE_GITHUB=	yes
GH_ACCOUNT=	zeroclaw-labs

CARGO_FEATURES=	channel-whatsapp-cloud memory-postgres whatsapp-web

PLIST_FILES=	bin/zeroclaw \
		bin/zeroclaw-acp-bridge

FETCH_ENV=	HTTP_USER_AGENT='Mozilla/5.0 (X11; Linux x86_64; rv:${FIREFOX_VERSION_CMD:sh}) Gecko/20100101 Firefox/${FIREFOX_VERSION_CMD:sh}'

post-install: .PHONY
.for _f in ${PLIST_FILES:Mbin/*}
	${STRIP_CMD} ${STAGEDIR}${PREFIX}/${_f}
.endfor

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
