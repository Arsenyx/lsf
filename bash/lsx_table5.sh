#!/bin/bash

# --- Определяем ширину терминала ---
#### TERM_WIDTH=${COLUMNS:-80}
# Попробовать взять ширину из COLUMNS, иначе через tput
TERM_WIDTH=${COLUMNS:-$(tput cols)}
# --- Функция вычисления ширины колонок ---
compute_widths() {
    max_perm=5; max_links=3; max_owner=5; max_group=5
    max_size=4; max_date=16; max_name=4
    for row in "${rows[@]}"; do
        IFS='|' read -r type perms links owner group size date name <<< "$row"
        (( ${#perms}  > max_perm  )) && max_perm=${#perms}
        (( ${#links}  > max_links )) && max_links=${#links}
        (( ${#owner}  > max_owner )) && max_owner=${#owner}
        (( ${#group}  > max_group )) && max_group=${#group}
        (( ${#size}   > max_size  )) && max_size=${#size}
        (( ${#date}   > max_date  )) && max_date=${#date}
        (( ${#name}   > max_name  )) && max_name=${#name}
    done

    # Рассчитываем максимальную ширину для колонки NAME с учетом ширины терминала
    local other_cols=$(( max_perm + max_links + max_owner + max_group + max_size + max_date + 6*7 )) # 7 символов на каждый разделитель и пробел
    max_name_width=$(( TERM_WIDTH - other_cols ))
    [ $max_name_width -lt 10 ] && max_name_width=10
}

# --- Функция рисования рамки ---
draw_line() {
    local left="$1"; local mid="$2"; local right="$3"
    printf "%s" "$left"
    printf "%0.s─" $(seq 1 $max_perm); printf "%s" "$mid"
    printf "%0.s─" $(seq 1 $max_links); printf "%s" "$mid"
    printf "%0.s─" $(seq 1 $max_owner); printf "%s" "$mid"
    printf "%0.s─" $(seq 1 $max_group); printf "%s" "$mid"
    printf "%0.s─" $(seq 1 $max_size); printf "%s" "$mid"
    printf "%0.s─" $(seq 1 $max_date); printf "%s" "$mid"
    printf "%0.s─" $(seq 1 $max_name_width); printf "%s\n" "$right"
}

# --- Функция вывода таблицы ---
print_table() {
    local title="$1"
    local data=("${!2}")

    rows=("${data[@]}")
    compute_widths

    # Верхняя рамка и заголовок
    draw_line "╭" "┬" "╮"
    header="│ $title"
    printf "%s%*s│\n" "$header" $((max_perm+max_links+max_owner+max_group+max_size+max_date+max_name_width+6-${#title})) ""
    draw_line "├" "┼" "┤"

    # Заголовки колонок
    printf "│ %-*s │ %-*s │ %-*s │ %-*s │ %-*s │ %-*s │ %-*s │\n" \
        $max_perm "PERMS" $max_links "LNK" $max_owner "OWNER" $max_group "GROUP" \
        $max_size "SIZE" $max_date "DATE" $max_name_width "NAME"
    draw_line "├" "┼" "┤"

    # Сортировка по имени
    IFS=$'\n' sorted=($(sort -t'|' -k8 <<<"${rows[*]}"))
    unset IFS

    # Вывод строк
    for row in "${sorted[@]}"; do
        IFS='|' read -r type perms links owner group size date name <<< "$row"

        # Обрезаем длинное имя
        display_name="$name"
        if [ ${#display_name} -gt $max_name_width ]; then
            display_name="${display_name:0:max_name_width-1}…"
        fi

        printf "│ %-*s │ %-*s │ %-*s │ %-*s │ %*s │ %-*s │ %-*s │\n" \
            $max_perm "$perms" $max_links "$links" $max_owner "$owner" $max_group "$group" \
            $max_size "$size" $max_date "$date" $max_name_width "$display_name"
    done

    draw_line "╰" "┴" "╯"
    echo
}

# --- Собираем данные ---
dirs=(); hidden_dirs=(); files=(); hidden_files=()

# Обычные директории
for d in */; do
    [ -e "$d" ] || continue
    perms=$(stat -c "%A" "$d")
    links=$(stat -c "%h" "$d")
    owner=$(stat -c "%U" "$d")
    group=$(stat -c "%G" "$d")
    size=$(du -sh -P "$d" 2>/dev/null | cut -f1)
    date=$(stat -c "%y" "$d" | cut -d'.' -f1)
    name=$(basename "$d")
    dirs+=("dir|$perms|$links|$owner|$group|$size|$date|$name")
done

# Скрытые директории
for d in .[!.]*/; do
    [ -e "$d" ] || continue
    perms=$(stat -c "%A" "$d")
    links=$(stat -c "%h" "$d")
    owner=$(stat -c "%U" "$d")
    group=$(stat -c "%G" "$d")
    size=$(du -sh -P "$d" 2>/dev/null | cut -f1)
    date=$(stat -c "%y" "$d" | cut -d'.' -f1)
    name=$(basename "$d")
    hidden_dirs+=("dir|$perms|$links|$owner|$group|$size|$date|$name")
done

# Обычные файлы
for f in *; do
    [ -f "$f" ] || continue
    perms=$(stat -c "%A" "$f")
    links=$(stat -c "%h" "$f")
    owner=$(stat -c "%U" "$f")
    group=$(stat -c "%G" "$f")
    size=$(ls -lh --color=always "$f" | awk '{print $5}')
    date=$(stat -c "%y" "$f" | cut -d'.' -f1)
    name="$f"
    files+=("file|$perms|$links|$owner|$group|$size|$date|$name")
done

# Скрытые файлы
for f in .[!.]*; do
    [ -f "$f" ] || continue
    perms=$(stat -c "%A" "$f")
    links=$(stat -c "%h" "$f")
    owner=$(stat -c "%U" "$f")
    group=$(stat -c "%G" "$f")
    size=$(ls -lh --color=always "$f" | awk '{print $5}')
    date=$(stat -c "%y" "$f" | cut -d'.' -f1)
    name="$f"
    hidden_files+=("file|$perms|$links|$owner|$group|$size|$date|$name")
done

# --- Вывод таблиц ---
[ ${#dirs[@]} -gt 0 ] && print_table "Directories" dirs[@]
[ ${#hidden_dirs[@]} -gt 0 ] && print_table "Hidden Directories" hidden_dirs[@]
[ ${#files[@]} -gt 0 ] && print_table "Files" files[@]
[ ${#hidden_files[@]} -gt 0 ] && print_table "Hidden Files" hidden_files[@]

