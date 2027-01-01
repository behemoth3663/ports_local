PORTNAME=	omniroute
PORTVERSION=	3.8.57
CATEGORIES=	local misc
MASTER_SITES=	LOCAL/o1vm/:npm

MAINTAINER=	none@freebsd.org
COMMENT=	Free AI Gateway
WWW=		https://omniroute.online/ https://github.com/cheaper-inference/OmniRoute

LICENSE=	MIT

FETCH_DEPENDS=	npm:www/npm \
		jq:textproc/jq \
		${LOCALBASE}/share/certs/ca-root-nss.crt:security/ca_root_nss

USES=		nodejs:run

GH_ACCOUNT=	cheaper-inference
GH_PROJECT=	OmniRoute

NO_BUILD=	yes
NO_ARCH=	yes

PACKAGE_NAME=	${PORTNAME}

FETCH_SCRIPT=	${PORTSDIR}/Tools/scripts/npmjs-fetch-with-dependencies.sh

OSTYPE_CMD=	${SYSCTL} -n kern.ostype

_NPM_NODEJS_ARCH_CONV_STR=	S/aarch64/arm64/:S/amd64/x64/:S/i386/ia32/
NPM_NODEJS_ARCH=		${ARCH:${_NPM_NODEJS_ARCH_CONV_STR}}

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
	@${CHMOD} +x ${STAGEDIR}${PREFIX}/lib/node_modules/${PACKAGE_NAME}/bin/omniroute.mjs
	@${CHMOD} +x ${STAGEDIR}${PREFIX}/lib/node_modules/${PACKAGE_NAME}/bin/reset-password.mjs
	@${CHMOD} +x ${STAGEDIR}${PREFIX}/lib/node_modules/${PACKAGE_NAME}/node_modules/@esbuild/${OSTYPE_CMD:sh:tl}-${NPM_NODEJS_ARCH}/bin/esbuild
	@${MKDIR} ${STAGEDIR}${PREFIX}/bin
	@${RLN} ${STAGEDIR}${PREFIX}/lib/node_modules/${PACKAGE_NAME}/bin/omniroute.mjs ${STAGEDIR}${PREFIX}/bin/${PACKAGE_NAME}
	@${RLN} ${STAGEDIR}${PREFIX}/lib/node_modules/${PACKAGE_NAME}/bin/reset-password.mjs ${STAGEDIR}${PREFIX}/bin/${PACKAGE_NAME}-reset-password

.include <bsd.port.mk>
