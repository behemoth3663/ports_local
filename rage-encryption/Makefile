PORTNAME=	rage
DISTVERSIONPREFIX=	v
DISTVERSION=	0.13.0
CATEGORIES=	local security
PKGNAMESUFFIX=	-encryption-local

MAINTAINER=	ehaupt@FreeBSD.org
COMMENT=	Simple, modern, and secure file encryption tool, using the age format
WWW=		https://github.com/${GH_ACCOUNT}/${GH_PROJECT}

LICENSE=	APACHE20 MIT
LICENSE_COMB=	dual
LICENSE_FILE_APACHE20=	${WRKSRC}/LICENSE-APACHE
LICENSE_FILE_MIT=	${WRKSRC}/LICENSE-MIT

LIB_DEPENDS=	libfuse.so:filesystems/fusefs-libs \
		libzstd.so:archivers/zstd

USES=		cargo
USE_GITHUB=	yes
GH_ACCOUNT=	str4d

CARGO_FEATURES=	fuser/libfuse mount

CONFLICTS=	rage

PLIST_FILES=	bin/${PORTNAME} \
		bin/${PORTNAME}-keygen \
		bin/${PORTNAME}-mount

#error: found a virtual manifest at `/usr/obj/usr/ports/local/rage-encryption/work/rage-0.11.0/Cargo.toml` instead of a package manifest
CARGO_CARGOTOML=	${WRKSRC}/${PORTNAME}/Cargo.toml
CARGO_INSTALL_PATH=	${PORTNAME}

FETCH_ENV=	HTTP_USER_AGENT='Mozilla/5.0 (X11; Linux x86_64; rv:${FIREFOX_VERSION_CMD:sh}) Gecko/20100101 Firefox/${FIREFOX_VERSION_CMD:sh}'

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
