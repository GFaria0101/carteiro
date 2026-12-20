# syntax=docker/dockerfile:1
FROM maven:3.9-eclipse-temurin-25 AS build
WORKDIR /src
COPY pom.xml .
# .mvn/maven.config: novas tentativas quando o Maven Central responde 429
COPY .mvn .mvn
# Camada só com as dependências: muda apenas quando o pom muda
RUN mvn -B -ntp dependency:go-offline
COPY src src
RUN mvn -B -q package -DskipTests

FROM eclipse-temurin:25-jre-alpine
ARG VERSION=dev
LABEL org.opencontainers.image.title="carteiro-api" \
      org.opencontainers.image.version="${VERSION}" \
      org.opencontainers.image.source="https://github.com/GFaria0101/carteiro"
# UID numérico: o Kubernetes só aceita runAsNonRoot quando consegue verificar o usuário
RUN addgroup -S -g 10001 app && adduser -S -u 10001 -G app app
WORKDIR /app
COPY --from=build /src/target/carteiro-api-*.jar app.jar
ENV APP_VERSION=${VERSION}
USER 10001:10001
EXPOSE 8080
HEALTHCHECK --interval=10s --timeout=3s --start-period=40s --retries=6 \
  CMD wget -qO- http://localhost:8080/actuator/health/readiness || exit 1
ENTRYPOINT ["java", "-XX:MaxRAMPercentage=75", "-jar", "app.jar"]
