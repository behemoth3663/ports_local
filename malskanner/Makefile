PORTNAME=	malskanner
PORTVERSION=	0.1.3
CATEGORIES=	local misc
MASTER_SITES=	LOCAL/o1vm/:npm

MAINTAINER=	none@freebsd.org
COMMENT=	Scan a repo for hidden prompt-injection before your AI agent trusts it
WWW=		https://github.com/${GH_ACCOUNT}/${GH_PROJECT}

LICENSE=	MIT

FETCH_DEPENDS=	npm:www/npm \
		jq:textproc/jq \
		${LOCALBASE}/share/certs/ca-root-nss.crt:security/ca_root_nss

USES=		cpe nodejs:run

CPE_VENDOR=	Octolabo
CPE_PRODUCT=	${PORTNAME}

NO_BUILD=	yes
NO_ARCH=	yes

PACKAGE_NAME=	${CPE_PRODUCT}
APPDIR=		${PREFIX}/lib/node_modules/${PACKAGE_NAME}

FETCH_SCRIPT=	${PORTSDIR}/Tools/scripts/npmjs-fetch-with-dependencies.sh

do-fetch: .PHONY
	DISTFILE=${PORTNAME}-${PORTVERSION}${EXTRACT_SUFX}; \
	if [ ! -f ${DISTDIR}/$${DISTFILE} ]; then \
		${RM} -fv -- ${FILESDIR}/package.json; \
		${SETENV} TMPDIR=${WRKDIR} LOCALBASE=${LOCALBASE} \
			${FETCH_SCRIPT} ${PACKAGE_NAME} ${PORTVERSION} ${FILESDIR}/package.json ${DISTDIR}/$${DISTFILE}; \
	fi

do-install: .PHONY
	@${MKDIR} ${STAGEDIR}${PREFIX}/lib
	@cd ${WRKSRC} && ${COPYTREE_SHARE} node_modules ${STAGEDIR}${PREFIX}/lib
	@${MKDIR} ${STAGEDIR}${PREFIX}/bin
	@${CHMOD} +x ${STAGEDIR}${APPDIR}/dist/cli.js
	@${RLN} ${STAGEDIR}${APPDIR}/dist/cli.js ${STAGEDIR}${PREFIX}/bin/${PORTNAME}

.include <bsd.port.mk>
