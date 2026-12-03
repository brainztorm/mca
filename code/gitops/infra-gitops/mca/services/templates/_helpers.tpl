{{- define "mca.platform" -}}
{{- $_ := required "platformName est absent de platform-values (fichier values.yaml)" .Values.platformName -}}
{{- end -}}
{{- /* Image publiée (values-published.yaml) : jamais de valeur par défaut. */ -}}
{{- define "mca.image" -}}
{{- $root := index . 0 -}}
{{- $name := index . 1 -}}
{{- required (printf "images.%s est absent de values-published.yaml (publication incomplète)" $name) (get $root.Values.images $name) -}}
{{- end -}}
{{- /* Réglage commun publié (values-published.yaml), rendu comme entrée d'environnement. */ -}}
{{- define "mca.setting" -}}
{{- $root := index . 0 -}}
{{- $name := index . 1 -}}
- {name: {{ $name }}, value: {{ required (printf "settings.%s est absent de values-published.yaml (publication incomplète)" $name) (get $root.Values.settings $name) | toString | quote }}}
{{- end -}}
