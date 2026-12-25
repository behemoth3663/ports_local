PORTNAME=	9routerx
PORTVERSION=	1.13.0
DISTVERSIONPREFIX=	v
CATEGORIES=	local misc

MAINTAINER=	none@FreeBSD.org
COMMENT=	Local AI gateway and OpenAI/Anthropic-compatible LLM router
WWW=		https://yanstd888.github.io/9routerx https://github.com/${GH_ACCOUNT}/${GH_PROJECT}

LICENSE=	MIT

BUILD_DEPENDS+=	ast:local/ast
BUILD_DEPENDS+=	bun:lang/bun
BUILD_DEPENDS+=	oxipng:graphics/oxipng
BUILD_DEPENDS+=	scour:textproc/py-scour@${PY_FLAVOR}

USES=		go:modules

GO_TARGET=	./cmd/${PORTNAME}

USE_GITHUB=	yes
GH_ACCOUNT=	yanstd888

USE_GITLAB=	nodefault

GO_LDFLAGS+=	-w
# local/garble is not used due to CGO_ENABLED=1
GO_LDFLAGS+=	-extldflags -static
GO_LDFLAGS+=	-X main.currentVersion=${PORTVERSION}
# ${WRKSRC}/internal/{updater,brand}
GO_LDFLAGS+=	-X 9routerx/proxy/internal/updater.CurrentVersion=${PORTVERSION}
GO_LDFLAGS+=	-X 9routerx/proxy/internal/brand.buildEpoch=${BUILD_EPOCH_CMD:sh:M*:[3]}
GO_ENV+=	GOEXPERIMENT=norandomizedheapbase64

PLIST_FILES=	bin/${PORTNAME}

_OPTIONS_extract+=	750:post-post-extract
post-post-extract: .PHONY
	${CP} ${PATCHDIR}/modules.txt ${WRKSRC}/vendor
	${LOCALBASE}/bin/oxipng --strip safe --preserve --recursive ${WRKSRC}/web
	${FIND} ${WRKSRC} -name '*.svg' -type f -exec ${SH} -c 'for f; do \
		${LOCALBASE}/bin/scour -i "$${f}" -o "$${f}.tmp" \
			--enable-viewboxing \
			--enable-id-stripping \
			--enable-comment-stripping \
			--shorten-ids \
			--indent=none \
		&& ${MV} "$${f}.tmp" "$${f}"; \
	done' ${SH} {} +
	cd ${WRKSRC} && ${LOCALBASE}/bin/bun web/scripts/web-build.ts
	if [ -d ${WRKSRC}/vendor/github.com/aws ]; then \
		${RM} -r ${WRKSRC}/internal/tracing; \
		${RM} -r ${WRKSRC}/vendor/github.com/aws/smithy-go/tracing; \
		${LOCALBASE}/bin/ast aws-smithy-go --verbose --directory ${WRKSRC}/vendor/github.com/aws ./...; \
	fi

pre-deps: .PHONY
	${TEST} -d ${PATCHDIR}_ && ${RM} -r ${PATCHDIR} || ${MV} ${PATCHDIR} ${PATCHDIR}_

pre-deps-all: .PHONY
	${CP} ${WRKSRC}/vendor/modules.txt ${PATCHDIR}_

post-deps-all: .PHONY
	${TEST} ! -d ${PATCHDIR}_ || ${MV} ${PATCHDIR}_ ${PATCHDIR}

.include "${}/etc/make.d/go-deps.mk"
.sinclude "${.CURDIR}/Makefile.deps"

.include <bsd.port.pre.mk>

BUILD_EPOCH_CMD=${GREP} --max-count=1 ^TIMESTAMP ${DISTINFO_FILE}

.include <bsd.port.post.mk>
