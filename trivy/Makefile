PORTNAME=	trivy
PORTVERSION=	0.77.0
DISTVERSIONPREFIX=	v
CATEGORIES=	local security
PKGNAMESUFFIX=	-local

MAINTAINER=	mfechner@FreeBSD.org
COMMENT=	Security scanner written in go
WWW=		https://trivy.dev https://${GO_MODULE}

LICENSE=	APACHE20

ONLY_FOR_ARCHS=		aarch64 amd64
ONLY_FOR_ARCHS_REASON=	module modernc.org/sqlite only supported on aarch64 and amd64

BUILD_DEPENDS+=	ast:local/ast

USES=		go:modules

USE_GITHUB=	yes
GH_ACCOUNT=	aquasecurity
GO_MOD_DIST=	github

GO_MODULE=	github.com/${GH_ACCOUNT}/${GH_PROJECT}
GO_TARGET=	./cmd/${PORTNAME}

GO_LDFLAGS+=	-w
GO_LDFLAGS+=	-extldflags -static
GO_LDFLAGS+=	-X ${GO_MODULE}/pkg/version/app.ver=${PORTVERSION}
GO_ENV+=	GOEXPERIMENT=jsonv2,norandomizedheapbase64

PLIST_FILES=	bin/${PORTNAME}

pre-build: .PHONY
	${RM} -r ${WRKSRC}/vendor/github.com/GoogleCloudPlatform/opentelemetry-operations-go
	${RM} -r ${WRKSRC}/vendor/github.com/Microsoft/hcsshim
	${RM} -r ${WRKSRC}/vendor/go.opentelemetry.io
	${RM} -r ${WRKSRC}/vendor/google.golang.org/grpc/experimental/opentelemetry
	${RM} -r ${WRKSRC}/vendor/google.golang.org/grpc/stats/opentelemetry
	${RM} -r ${WRKSRC}/vendor/otelconnect
	${RM} ${WRKSRC}/vendor/github.com/docker/cli/cli/command/telemetry_docker.go
	${RM} ${WRKSRC}/vendor/github.com/dylibso/observe-sdk/go/otel_formatter.go
	${RM} ${WRKSRC}/vendor/github.com/go-openapi/runtime/client/opentelemetry.go
	${RM} ${WRKSRC}/vendor/github.com/googleapis/gax-go/v2/telemetry.go
	${RM} -r ${WRKSRC}/vendor/github.com/aws/smithy-go/tracing
	${LOCALBASE}/bin/ast aws-smithy-go --verbose --directory ${WRKSRC}/vendor/github.com/aws ./...

post-install: .PHONY
	${MKDIR} ${STAGEDIR}${DATADIR}
	${INSTALL_DATA} ${WRKSRC}/contrib/*.tpl ${STAGEDIR}${DATADIR}/
	${FIND} -s ${STAGEDIR}${DATADIR} -not -type d | ${SORT} | \
		${SED} -e 's#^${STAGEDIR}${PREFIX}/##' | \
		${SED} -E -e '/sample$$/ s#^#@sample #; \
		s#${DATADIR_REL}/bin#@(,,555) ${DATADIR_REL}/bin#; ' >> ${TMPPLIST}
	${CAT} ${TMPPLIST}

.include <bsd.port.mk>
