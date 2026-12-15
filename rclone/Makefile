PORTNAME=	rclone
PORTVERSION=	1.76.1
DISTVERSIONPREFIX=	v
CATEGORIES=	local net
PKGNAMESUFFIX=	-local

MAINTAINER=	tremere@cainites.net
COMMENT=	Sync files to and from various cloud services
WWW=		https://rclone.org/ https://${GO_MODULE}

LICENSE=	MIT
LICENSE_FILE=	${WRKSRC}/COPYING

RUN_DEPENDS=	ca_root_nss>=0:security/ca_root_nss

BUILD_DEPENDS+=	ast:local/ast

USES=		go:modules
GO_MODULE=	github.com/${PORTNAME}/${PORTNAME}

PLIST_FILES=	bin/${PORTNAME} \
		share/man/man1/${PORTNAME}.1.gz

JQ_GETVER_EXPR=	.[0].name | gsub("[-a-z]"; "")

CGO_ENABLED=	0
GO_LDFLAGS+=	-w
GO_LDFLAGS+=	-X ${GO_MODULE}/fs.VersionSuffix=
GO_ENV+=	GOEXPERIMENT=norandomizedheapbase64

OPTIONS_DEFINE=	CMOUNT

CMOUNT_DESC=		Enable cmount command (depends on fusefs-libs)
CMOUNT_LIB_DEPENDS=	libfuse.so:filesystems/fusefs-libs
CMOUNT_VARS=		GO_BUILDFLAGS+="-tags cmount"

pre-build: .PHONY
	${RM} -r ${WRKSRC}/vendor/go.opentelemetry.io
	${RM} ${WRKSRC}/vendor/github.com/googleapis/gax-go/v2/telemetry.go
	${RM} -r ${WRKSRC}/vendor/github.com/aws/smithy-go/tracing
	${LOCALBASE}/bin/ast aws-smithy-go --verbose --directory ${WRKSRC}/vendor/github.com/aws ./...

post-install: .PHONY
	${INSTALL_MAN} ${WRKSRC}/${PORTNAME}.1 ${STAGEDIR}${PREFIX}/share/man/man1

.include <bsd.port.mk>
