# syntax=docker/dockerfile:1
# Stage 1: restore + publish
FROM mcr.microsoft.com/dotnet/sdk:8.0 AS build
WORKDIR /app
COPY CdcSearchConsumer.csproj ./
RUN dotnet restore
COPY . .
RUN dotnet publish -c Release -o /out

# Stage 2: runtime
FROM mcr.microsoft.com/dotnet/aspnet:8.0 AS runtime
WORKDIR /app
COPY --from=build /out ./
EXPOSE 3000
ENTRYPOINT ["dotnet", "CdcSearchConsumer.dll"]
