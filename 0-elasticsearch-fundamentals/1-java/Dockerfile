# ───── Stage 1: build ─────
FROM maven:3.9-eclipse-temurin-21 AS build
WORKDIR /app
COPY pom.xml ./
RUN mvn -q -e dependency:go-offline
COPY src ./src
RUN mvn -q -e clean package -DskipTests

# ───── Stage 2: runtime ─────
FROM eclipse-temurin:21-jre-alpine
WORKDIR /app
COPY --from=build /app/target/search-api.jar ./app.jar
EXPOSE 3000
CMD ["java", "-jar", "app.jar"]
