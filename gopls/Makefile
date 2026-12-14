PORTNAME=	gopls
DISTVERSIONPREFIX=	v
DISTVERSION=	0.25.0
CATEGORIES=	local devel
PKGNAMESUFFIX=	-local

MAINTAINER=	fuz@FreeBSD.org
COMMENT=	Go language LSP server
WWW=		https://pkg.go.dev/golang.org/x/tools/gopls https://github.com/${GH_ACCOUNT}/${GH_PROJECT}/tree/master/${PORTNAME}

LICENSE=	BSD3CLAUSE
LICENSE_FILE=	${WRKSRC:H}/LICENSE

USES=		go:modules

USE_GITHUB=	yes
GH_ACCOUNT=	golang
GH_PROJECT=	tools
GH_TAGNAME=	${PORTNAME}/${DISTVERSIONFULL}

JQ_GETVER_EXPR=	first(.[].name | select(startswith("${PORTNAME}/v"))) | ltrimstr("${PORTNAME}/v")

WRKSRC_SUBDIR=	${PORTNAME}

CGO_ENABLED=	0
GO_LDFLAGS+=	-w
GO_LDFLAGS+=	-X main.version=${DISTVERSIONFULL}
GO_ENV+=	GOEXPERIMENT=norandomizedheapbase64

PLIST_FILES=	bin/${PORTNAME}

M2T_OFFLINE=	true
.export	M2T_OFFLINE

clean-unused: .PHONY clean patch
	${RM} -r ${WRKSRC}/vendor
	( ${MAKE} -C ${.CURDIR} gomod-vendor | \
		${GREP} --extended-regexp --invert-match '^(/|=+>|\*+[[:blank:]]+Error)' | \
		${SED} -r -e '/\r$$/d' -e '/^[[:blank:]]+"message":/d' -e '/\\}/d' -e '/^[[:blank:]]*$$/d' \
		> ${.CURDIR}/Makefile.deps )
	${CP} ${WRKSRC}/vendor/modules.txt ${PATCHDIR}
	${PATCH} --directory ${.CURDIR} < ${.CURDIR}/patch-Makefile.deps
	( ${MAKE} -C ${.CURDIR} makesum )

.if "${.TARGETS:M*deps}" == ""
post-extract: .PHONY
	@${CP} ${PATCHDIR}/modules.txt ${WRKSRC}/vendor
	@${RM} -r ${WRKSRC}/internal/telemetry
	@${RM} -r ${WRKSRC}/vendor/golang.org/x/tools/gopls
	@${FIND} ${WRKSRC} -name counters.go -type f -delete
.endif

pre-deps: .PHONY
	${TEST} -d ${PATCHDIR}_ && ${RM} -r ${PATCHDIR} || ${MV} ${PATCHDIR} ${PATCHDIR}_

pre-deps-all: .PHONY
	${CP} ${WRKSRC}/vendor/modules.txt ${PATCHDIR}_
	${RM} ${.CURDIR}/generated.deps.mk
	( ${MAKE} -C ${.CURDIR} make-from-deps GHT_ACNT=golang GHT_PROJ=exp GHT_PATH=golang.org/x/exp/typeparams )
	( ${MAKE} -C ${.CURDIR} make-from-deps GHT_ACNT=mvdan GHT_PROJ=xurls GHT_PATH=mvdan.cc/xurls/v2 )

make-from-deps: .PHONY
	@${SED} -rn \
		's|^[[:blank:]]*#[[:blank:]]*::([v0-9.a-f]+):.*/(vendor/${GHT_PATH})[[:blank:]].*$$|GH_TUPLE+=${GHT_ACNT}:${GHT_PROJ}:\1:${GHT_ACNT:tl:S/-/_/g}_${GHT_PROJ:tl:S/-/_/g}/\2|p' \
	${.CURDIR}/Makefile.deps >>${.CURDIR}/generated.deps.mk

post-deps-all: .PHONY
	${TEST} -d ${PATCHDIR}_ && ${MV} ${PATCHDIR}_ ${PATCHDIR} || :

.include "${}/etc/make.d/go-deps.mk"
.sinclude "${.CURDIR}/Makefile.deps"

#-golang:telemetry:cc96b6e0d3d9:golang_telemetry/vendor/golang.org/x/telemetry
GH_TUPLE:=	${GH_TUPLE:Ngolang\:telemetry\:*}

GH_TUPLE+=	golang:vuln:v1.9.0:golang_vuln/vendor/golang.org/x/vuln

.sinclude "${.CURDIR}/generated.deps.mk"

GH_TUPLE:=	${GH_TUPLE:S|/typeparams$||1}

.include <bsd.port.mk>
