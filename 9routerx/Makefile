PORTNAME=	9routerx
PORTVERSION=	1.8.0
DISTVERSIONPREFIX=	v
CATEGORIES=	local misc

MAINTAINER=	dmgk@FreeBSD.org
COMMENT=	Simple, modern and secure file encryption tool
WWW=		https://yanstd888.github.io/9routerx https://github.com/${GH_ACCOUNT}/${GH_PROJECT}

LICENSE=	MIT

BUILD_DEPENDS=	bun:lang/bun

USES=		go:modules

GO_TARGET=	./cmd/${PORTNAME}

USE_GITHUB=	yes
GH_ACCOUNT=	yanstd888

USE_GITLAB=	nodefault

GO_LDFLAGS+=	-w
GO_LDFLAGS+=	-extldflags -static
GO_LDFLAGS+=	-X 9routerx/proxy/internal/updater.CurrentVersion=${PORTVERSION}
GO_LDFLAGS+=	-X 9routerx/proxy/internal/brand.buildEpoch=${SOURCE_DATE_EPOCH_CMD:sh}
GO_ENV+=	GOEXPERIMENT=norandomizedheapbase64

PLIST_FILES=	bin/${PORTNAME}

_OPTIONS_extract+=	750:post-post-extract
post-post-extract: .PHONY
	@${CP} ${PATCHDIR}/modules.txt ${WRKSRC}/vendor

pre-build: .PHONY
	cd ${WRKSRC} && ${LOCALBASE}/bin/bun web/scripts/web-build.ts

pre-deps: .PHONY
	${TEST} -d ${PATCHDIR}_ && ${RM} -r ${PATCHDIR} || ${MV} ${PATCHDIR} ${PATCHDIR}_

pre-deps-all: .PHONY
	${CP} ${WRKSRC}/vendor/modules.txt ${PATCHDIR}_

post-deps-all: .PHONY
	${TEST} ! -d ${PATCHDIR}_ || ${MV} ${PATCHDIR}_ ${PATCHDIR}

.include "${}/etc/make.d/go-deps.mk"
.sinclude "${.CURDIR}/Makefile.deps"

.include <bsd.port.pre.mk>

SOURCE_DATE_EPOCH_CMD=	date -ur \
			$$(${GREP} --max-count=1 TIMESTAMP ${DISTINFO_FILE} | ${CUT} -d' ' -f3) \
			'+%FT%TZ'

.include <bsd.port.post.mk>
