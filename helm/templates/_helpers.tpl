{{/* Chart name helpers. */}}
{{- define "monster.name" -}}
{{- default .Chart.Name .Values.nameOverride | trunc 63 | trimSuffix "-" }}
{{- end }}

{{- define "monster.fullname" -}}
{{- if .Values.fullnameOverride }}
{{- .Values.fullnameOverride | trunc 63 | trimSuffix "-" }}
{{- else }}
{{- $name := default .Chart.Name .Values.nameOverride }}
{{- if contains $name .Release.Name }}
{{- .Release.Name | trunc 63 | trimSuffix "-" }}
{{- else }}
{{- printf "%s-%s" .Release.Name $name | trunc 63 | trimSuffix "-" }}
{{- end }}
{{- end }}
{{- end }}

{{- define "monster.chart" -}}
{{- printf "%s-%s" .Chart.Name .Chart.Version | replace "+" "_" | trunc 63 | trimSuffix "-" }}
{{- end }}

{{- define "monster.labels" -}}
helm.sh/chart: {{ include "monster.chart" . }}
{{ include "monster.selectorLabels" . }}
app.kubernetes.io/managed-by: {{ .Release.Service }}
{{- end }}

{{- define "monster.selectorLabels" -}}
app.kubernetes.io/name: {{ include "monster.name" . }}
app.kubernetes.io/instance: {{ .Release.Name }}
{{- end }}

{{- define "monster.componentLabels" -}}
{{ include "monster.labels" .context }}
app.kubernetes.io/component: {{ .component }}
{{- end }}

{{- define "monster.componentSelectorLabels" -}}
{{ include "monster.selectorLabels" .context }}
app.kubernetes.io/component: {{ .component }}
{{- end }}

{{- define "monster.serviceAccountName" -}}
{{- if .Values.serviceAccount.create }}
{{- default (include "monster.fullname" .) .Values.serviceAccount.name }}
{{- else }}
{{- default "default" .Values.serviceAccount.name }}
{{- end }}
{{- end }}

{{/* Name of the Secret holding the four service config files. */}}
{{- define "monster.configSecretName" -}}
{{- printf "%s-config" (include "monster.fullname" .) }}
{{- end }}

{{/* Name of the Secret holding infrastructure credentials. */}}
{{- define "monster.credentialsSecretName" -}}
{{- printf "%s-credentials" (include "monster.fullname" .) }}
{{- end }}

{{/* host:port helpers */}}
{{- define "monster.mysql.host" -}}
{{- default (printf "%s-mysql" (include "monster.fullname" .)) .Values.mysql.host }}
{{- end }}
{{- define "monster.redis.host" -}}
{{- default (printf "%s-redis" (include "monster.fullname" .)) .Values.redis.host }}
{{- end }}
{{- define "monster.kafka.host" -}}
{{- default (printf "%s-kafka" (include "monster.fullname" .)) .Values.kafka.host }}
{{- end }}
{{- define "monster.mongo.host" -}}
{{- default (printf "%s-mongo" (include "monster.fullname" .)) .Values.mongo.host }}
{{- end }}
{{- define "monster.usercenter.host" -}}
{{- printf "%s-usercenter" (include "monster.fullname" .) }}
{{- end }}
{{- define "monster.sms.host" -}}
{{- printf "%s-sms" (include "monster.fullname" .) }}
{{- end }}
{{- define "monster.jaeger.host" -}}
{{- printf "%s-jaeger" (include "monster.fullname" .) }}
{{- end }}

{{/* Image for a named application service. Usage: dict "name" "sms" "context" . */}}
{{- define "monster.image" -}}
{{- $img := index .context.Values.images .name }}
{{- printf "%s:%s" $img.repository (default .context.Chart.AppVersion $img.tag) }}
{{- end }}

{{- define "monster.imagePullSecrets" -}}
{{- with .Values.global.imagePullSecrets }}
imagePullSecrets:
{{- toYaml . | nindent 2 }}
{{- end }}
{{- end }}

{{- define "monster.storageClass" -}}
{{- $class := .Values.global.storageClass }}
{{- if $class }}
{{- if eq $class "-" }}
storageClassName: ""
{{- else }}
storageClassName: {{ $class | quote }}
{{- end }}
{{- end }}
{{- end }}
