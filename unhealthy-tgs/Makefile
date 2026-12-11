PORTNAME=	unhealthy-tgs
PORTVERSION=	0.1.48
DISTVERSIONPREFIX=	v
CATEGORIES=	local sysutils

MAINTAINER=	none@freebsd.org
COMMENT=	Get unhealthy target groups of Load Balancers
WWW=		https://github.com/${GH_ACCOUNT}/${GH_PROJECT}/tree/main/cmd/${PORTNAME}

LICENSE=	BSD3CLAUSE

USES=		go:1.27,modules

BUILD_DEPENDS+=	ast:local/ast
BUILD_DEPENDS+=	garble:local/garble

USE_GITHUB=	yes
GH_ACCOUNT=	omilevskyi
GH_PROJECT=	go

WRKSRC_SUBDIR=	cmd/${PORTNAME}

PLIST_FILES=	bin/${PORTNAME}

CGO_ENABLED=	0
GO_LDFLAGS+=	-w
GO_LDFLAGS+=	-X main.version=${PORTVERSION}
GO_LDFLAGS+=	-X main.commit=${COMMIT_CMD:sh}
GO_ENV+=	GOEXPERIMENT=norandomizedheapbase64

M2T_OFFLINE=	true
.export	M2T_OFFLINE

do-build: .PHONY
	( cd ${GO_WRKSRC} && ${ECHO_MSG} "===>  Building ${PORTNAME} from ." && \
		${SETENVI} ${WRK_ENV} ${MAKE_ENV} ${GO_ENV} GOMAXPROCS=${MAKE_JOBS_NUMBER} GOPROXY=off \
			${LOCALBASE}/bin/garble -tiny build ${GO_BUILDFLAGS} -o ${GO_WRKDIR_BIN}/${PORTNAME} . )

post-extract: .PHONY
	${RM} ${WRKSRC}/../../go.work
	${MKDIR} ${WRKSRC}/vendor
	${CP} ${PATCHDIR}/modules.txt ${WRKSRC}/vendor
	if [ -d ${WRKSRC}/vendor/github.com/aws ]; then \
		${RM} -r ${WRKSRC}/vendor/github.com/aws/smithy-go/tracing; \
		${LOCALBASE}/bin/ast aws-smithy-go --verbose --directory ${WRKSRC}/vendor/github.com/aws ./...; \
	fi

pre-deps: .PHONY
	${TEST} -d ${PATCHDIR}_ && ${RM} -r ${PATCHDIR} || ${MV} ${PATCHDIR} ${PATCHDIR}_

post-deps-all: .PHONY
	${TEST} ! -d ${PATCHDIR}_ || ${MV} ${PATCHDIR}_ ${PATCHDIR}

pre-deps-all: .PHONY
	${CP} ${WRKSRC}/vendor/modules.txt ${PATCHDIR}_

.include "${}/etc/make.d/go-deps.mk"
.sinclude "${.CURDIR}/Makefile.deps"

GH_TUPLE:=	${GH_TUPLE:N*/vendor/github.com/aws/aws-sdk-go-v2/*}

.include <bsd.port.pre.mk>

COMMIT_CMD=	git ls-remote \
	https://github.com/${GH_ACCOUNT}/${GH_PROJECT} \
	refs/tags/${DISTVERSIONFULL}^{} | ${CUT} -c1-7

.include <bsd.port.post.mk>
