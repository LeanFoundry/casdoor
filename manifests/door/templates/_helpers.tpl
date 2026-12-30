{{/*
"casdoor" for the chart published under that name and for a release that was installed with it, else "door".
Such a release keeps its names, its claim and its default database.
*/}}
{{- define "door.defaultName" -}}
{{- $old := .Release.Name }}
{{- if not (contains "casdoor" $old) }}
{{- $old = printf "%s-casdoor" $old }}
{{- end }}
{{- $deployment := lookup "apps/v1" "Deployment" .Release.Namespace (.Values.fullnameOverride | default $old | trunc 63 | trimSuffix "-") }}
{{- if eq (dig "metadata" "labels" "app.kubernetes.io/name" "" $deployment) "casdoor" -}}
casdoor
{{- else -}}
{{ .Chart.Name }}
{{- end }}
{{- end }}

{{/*
Expand the name of the chart.
*/}}
{{- define "door.name" -}}
{{- default (include "door.defaultName" .) .Values.nameOverride | trunc 63 | trimSuffix "-" }}
{{- end }}

{{/*
Create a default fully qualified app name.
We truncate at 63 chars because some Kubernetes name fields are limited to this (by the DNS naming spec).
If release name contains chart name it will be used as a full name.
*/}}
{{- define "door.fullname" -}}
{{- if .Values.fullnameOverride }}
{{- .Values.fullnameOverride | trunc 63 | trimSuffix "-" }}
{{- else }}
{{- $name := default (include "door.defaultName" .) .Values.nameOverride }}
{{- if contains $name .Release.Name }}
{{- .Release.Name | trunc 63 | trimSuffix "-" }}
{{- else }}
{{- printf "%s-%s" .Release.Name $name | trunc 63 | trimSuffix "-" }}
{{- end }}
{{- end }}
{{- end }}

{{/*
Create chart name and version as used by the chart label.
*/}}
{{- define "door.chart" -}}
{{- printf "%s-%s" .Chart.Name .Chart.Version | replace "+" "_" | trunc 63 | trimSuffix "-" }}
{{- end }}

{{/*
Common labels
*/}}
{{- define "door.labels" -}}
helm.sh/chart: {{ include "door.chart" . }}
{{ include "door.selectorLabels" . }}
{{- if .Chart.AppVersion }}
app.kubernetes.io/version: {{ .Chart.AppVersion | quote }}
{{- end }}
app.kubernetes.io/managed-by: {{ .Release.Service }}
{{- end }}

{{/*
Selector labels
*/}}
{{- define "door.selectorLabels" -}}
app.kubernetes.io/name: {{ include "door.name" . }}
app.kubernetes.io/instance: {{ .Release.Name }}
{{- end }}

{{/*
Create the name of the service account to use
*/}}
{{- define "door.serviceAccountName" -}}
{{- if .Values.serviceAccount.create }}
{{- default (include "door.fullname" .) .Values.serviceAccount.name }}
{{- else }}
{{- default "default" .Values.serviceAccount.name }}
{{- end }}
{{- end }}

{{/*
pqlite, postgres or sqlite
*/}}
{{- define "door.driver" -}}
{{- $driver := .Values.database.driver | default (ternary "sqlite" "pqlite" (eq (include "door.defaultName" .) "casdoor")) }}
{{- if not (has $driver (list "pqlite" "postgres" "sqlite")) }}
{{- fail "database.driver must be pqlite, postgres or sqlite" }}
{{- end }}
{{- if and (eq $driver "pqlite") (semverCompare "<1.29.0-0" .Capabilities.KubeVersion.Version) }}
{{- fail "database.driver pqlite needs Kubernetes 1.29 or newer, use sqlite or postgres" }}
{{- end }}
{{- $driver }}
{{- end }}

{{- define "door.databaseName" -}}
{{- .Values.database.databaseName | default (include "door.defaultName" .) }}
{{- end }}

{{/*
Create dataSourceName used in app.conf
*/}}
{{- define "door.dataSourceName" -}}
{{- $driver := include "door.driver" . }}
{{- if eq $driver "pqlite" -}}
"user=postgres host=127.0.0.1 port=5432 dbname={{ include "door.databaseName" . }} sslmode=disable"
{{- else if eq $driver "postgres" -}}
"user={{ .Values.database.user }} password={{ .Values.database.password }} host={{ .Values.database.host }} port={{ .Values.database.port }} dbname={{ include "door.databaseName" . }} sslmode={{ .Values.database.sslMode }}"
{{- else -}}
file:/data/door.db?cache=shared&_pragma=busy_timeout(5000)&_pragma=journal_mode(WAL)
{{- end }}
{{- end }}

{{/*
The name in the `config` of values written for the casdoor chart
*/}}
{{- define "casdoor.dataSourceName" -}}
{{- include "door.dataSourceName" . }}
{{- end }}

{{/*
Name of the Secret holding app.conf
*/}}
{{- define "door.configSecretName" -}}
{{- .Values.configFromSecret | default (printf "%s-config" (include "door.fullname" .)) }}
{{- end }}

{{/*
Name of the volume claim of the database
*/}}
{{- define "door.claimName" -}}
{{- .Values.persistence.existingClaim | default (printf "%s-data" (include "door.fullname" .)) }}
{{- end }}

{{/*
Name of the Secret holding the init data
*/}}
{{- define "door.initDataSecretName" -}}
{{- .Values.initData.existingSecret | default (printf "%s-init-data" (include "door.fullname" .)) }}
{{- end }}

{{/*
Key of the init data file in its Secret
*/}}
{{- define "door.initDataKey" -}}
{{- if .Values.initData.existingSecret }}
{{- .Values.initData.existingSecretKey }}
{{- else }}
{{- "init_data.json" }}
{{- end }}
{{- end }}
