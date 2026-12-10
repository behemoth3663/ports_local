PORTNAME=	age
DISTVERSIONPREFIX=	v
DISTVERSION=	1.4.0
CATEGORIES=	local security
PKGNAMESUFFIX=	-local

MAINTAINER=	dmgk@FreeBSD.org
COMMENT=	Simple, modern and secure file encryption tool
WWW=		https://github.com/${GH_ACCOUNT}/${GH_PROJECT}

LICENSE=	BSD3CLAUSE

BUILD_DEPENDS=	garble:local/garble

USES=		go:modules

GO_TARGET=	./cmd/${PORTNAME} \
		./cmd/${PORTNAME}-keygen

USE_GITHUB=	yes
GH_ACCOUNT=	FiloSottile

CGO_ENABLED=	0
GO_LDFLAGS+=	-w
GO_LDFLAGS+=	-X main.Version=${DISTVERSIONFULL}
GO_ENV+=	GOEXPERIMENT=norandomizedheapbase64

PLIST_FILES=	bin/${PORTNAME} \
		bin/${PORTNAME}-keygen \
		share/man/man1/${PORTNAME}-keygen.1.gz \
		share/man/man1/${PORTNAME}.1.gz

do-build: .PHONY
.for _target in ${GO_TARGET}
	( cd ${GO_WRKSRC} && ${ECHO_MSG} "===>  Building ${PORTNAME} from ${_target}" && \
		${SETENVI} ${WRK_ENV} ${MAKE_ENV} ${GO_ENV} GOMAXPROCS=${MAKE_JOBS_NUMBER} GOPROXY=off \
			${LOCALBASE}/bin/garble -tiny build ${GO_BUILDFLAGS} -o ${GO_WRKDIR_BIN}/${_target:T} ${_target} )
.endfor

post-install: .PHONY
	${INSTALL_MAN} ${WRKSRC}/doc/*.1 ${STAGEDIR}${PREFIX}/share/man/man1

pre-deps: .PHONY
	${TEST} -d ${PATCHDIR}_ && ${RM} -r ${PATCHDIR} || ${MV} ${PATCHDIR} ${PATCHDIR}_

pre-deps-all: .PHONY
	${CP} ${WRKSRC}/vendor/modules.txt ${PATCHDIR}_

post-deps-all: .PHONY
	${TEST} ! -d ${PATCHDIR}_ || ${MV} ${PATCHDIR}_ ${PATCHDIR}

post-extract: .PHONY
	@${CP} ${PATCHDIR}/modules.txt ${WRKSRC}/vendor

.include "${}/etc/make.d/go-deps.mk"
.sinclude "${.CURDIR}/Makefile.deps"
.include <bsd.port.mk>
