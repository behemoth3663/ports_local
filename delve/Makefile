PORTNAME=	delve
PORTVERSION=	1.28.0
DISTVERSIONPREFIX=	v
CATEGORIES=	local devel
PKGNAMESUFFIX=	-local

MAINTAINER=	dmitry.wagin@ya.ru
COMMENT=	Debugger for the Go programming language
WWW=		https://${GO_PKGNAME}

LICENSE=	MIT

ONLY_FOR_ARCHS=	amd64

USES=		go:modules

USE_GITHUB=	yes
GH_ACCOUNT=	go-delve

GO_PKGNAME=	github.com/${GH_ACCOUNT}/${PORTNAME}
GO_TARGET=	./cmd/dlv

# -extldflags -static option cannot be used because of ld.lld error: undefined symbol: elf_version
GO_LDFLAGS+=	-w
GO_ENV+=	GOEXPERIMENT=norandomizedheapbase64

CONFLICTS_INSTALL=	dlv # bin/dlv

PLIST_FILES=	bin/dlv

clean-unused: .PHONY clean patch
	${CP} -a ${WRKSRC}/go.mod ${WRKSRC}/go.mod.orig
	${CP} -a ${WRKSRC}/go.sum ${WRKSRC}/go.sum.orig
	${CP} -a ${WRKSRC}/vendor/modules.txt ${WRKSRC}/modules.txt.orig
	( cd ${WRKSRC} && ${GO_CMD} mod tidy -v )
	${RM} -r ${WRKSRC}/vendor
	( cd ${WRKSRC} && ${GO_CMD} mod vendor )
	${MV} ${WRKSRC}/modules.txt.orig ${WRKSRC}/vendor
	( cd ${WRKSRC} && ${SETENV} TZ=UTC ${DIFF} --unified=3 --minimal -- go.mod.orig go.mod | \
		${SED} -e '/^---/s|\.[0-9]* +0000$$| UTC|' -e '/^+++/s|\([[:blank:]][-0-9:.+]*\)*$$||' >${PATCHDIR}/patch-go.mod )
	( cd ${WRKSRC} && ${SETENV} TZ=UTC ${DIFF} --unified=3 --minimal -- go.sum.orig go.sum | \
		${SED} -e '/^---/s|\.[0-9]* +0000$$| UTC|' -e '/^+++/s|\([[:blank:]][-0-9:.+]*\)*$$||' >${PATCHDIR}/patch-go.sum )
	( cd ${WRKSRC} && ${SETENV} TZ=UTC ${DIFF} --unified=3 --minimal -- vendor/modules.txt.orig vendor/modules.txt | \
		${SED} -e '/^---/s|\.[0-9]* +0000$$| UTC|' -e '/^+++/s|\([[:blank:]][-0-9:.+]*\)*$$||' >${PATCHDIR}/patch-vendor-modules.txt )

.include <bsd.port.mk>
