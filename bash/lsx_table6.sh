#!/bin/bash

# --- Определяем ширину терминала ---
TERM_WIDTH=${COLUMNS:-$(tput cols 2>/dev/null || echo 80)}

# --- Функция вычисления ширины колонок ---
compute_widths() {
    max_perm=5; max_links=4; max_owner=5; max_group=5
    max_size=4; max_date=19; max_name=4
    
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
    local other_cols=$(( max_perm + max_links + max_owner + max_group + max_size + max_date + 7*3 + 4*2 )) # 7 колонок, разделители
    max_name_width=$(( TERM_WIDTH - other_cols ))
    [ $max_name_width -lt 10 ] && max_name_width=10
    [ $max_name_width -gt 80 ] && max_name_width=80 # Ограничим максимальную ширину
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
    local total_width=$((max_perm + max_links + max_owner + max_group + max_size + max_date + max_name_width + 6*3 + 4*2))
    local padding_left=$(( (total_width - ${#title} - 2) / 2 ))
    local padding_right=$(( total_width - ${#title} - 2 - padding_left ))
    printf "│%*s%s%*s│\n" $padding_left "" "$title" $padding_right ""
    draw_line "├" "┼" "┤"

    # Заголовки колонок (числовые колонки выравниваем по правому краю)
    printf "│ %-*s │ %*s │ %-*s │ %-*s │ %*s │ %-*s │ %-*s │\n" \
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

        # Выравнивание: LNK и SIZE - по правому краю, остальные - по левому
        printf "│ %-*s │ %*s │ %-*s │ %-*s │ %*s │ %-*s │ %-*s │\n" \
            $max_perm "$perms" $max_links "$links" $max_owner "$owner" $max_group "$group" \
            $max_size "$size" $max_date "$date" $max_name_width "$display_name"
    done

    draw_line "╰" "┴" "╯"
    echo
}

# --- Собираем данные ---
dirs=(); hidden_dirs=(); files=(); hidden_files=()

# Функция для получения размера в удобочитаемом формате
get_human_size() {
    local path="$1"
    local size
    if [ -d "$path" ]; then
        size=$(du -sh -P "$path" 2>/dev/null | cut -f1)
    else
        # Используем stat для файлов, это быстрее чем ls
        size=$(stat -c "%s" "$path" 2>/dev/null)
        if [ -n "$size" ]; then
            if [ $size -ge 1073741824 ]; then
                size=$(echo "scale=1; $size/1073741824" | bc)G
            elif [ $size -ge 1048576 ]; then
                size=$(echo "scale=1; $size/1048576" | bc)M
            elif [ $size -ge 1024 ]; then
                size=$(echo "scale=1; $size/1024" | bc)K
            else
                size="${size}B"
            fi
        else
            size="0B"
        fi
    fi
    echo "$size"
}

# Обычные директории
for d in */; do
    [ -e "$d" ] || continue
    perms=$(stat -c "%A" "$d" 2>/dev/null || echo "?????????")
    links=$(stat -c "%h" "$d" 2>/dev/null || echo "0")
    owner=$(stat -c "%U" "$d" 2>/dev/null || echo "unknown")
    group=$(stat -c "%G" "$d" 2>/dev/null || echo "unknown")
    size=$(get_human_size "$d")
    date=$(stat -c "%y" "$d" 2>/dev/null | cut -d'.' -f1)
    [ -z "$date" ] && date="1970-01-01 00:00:00"
    name=$(basename "$d")
    dirs+=("dir|$perms|$links|$owner|$group|$size|$date|$name")
done

# Скрытые директории
for d in .[!.]*/; do
    [ -e "$d" ] || continue
    perms=$(stat -c "%A" "$d" 2>/dev/null || echo "?????????")
    links=$(stat -c "%h" "$d" 2>/dev/null || echo "0")
    owner=$(stat -c "%U" "$d" 2>/dev/null || echo "unknown")
    group=$(stat -c "%G" "$d" 2>/dev/null || echo "unknown")
    size=$(get_human_size "$d")
    date=$(stat -c "%y" "$d" 2>/dev/null | cut -d'.' -f1)
    [ -z "$date" ] && date="1970-01-01 00:00:00"
    name=$(basename "$d")
    hidden_dirs+=("dir|$perms|$links|$owner|$group|$size|$date|$name")
done

# Обычные файлы
for f in *; do
    [ -f "$f" ] || continue
    perms=$(stat -c "%A" "$f" 2>/dev/null || echo "?????????")
    links=$(stat -c "%h" "$f" 2>/dev/null || echo "0")
    owner=$(stat -c "%U" "$f" 2>/dev/null || echo "unknown")
    group=$(stat -c "%G" "$f" 2>/dev/null || echo "unknown")
    size=$(get_human_size "$f")
    date=$(stat -c "%y" "$f" 2>/dev/null | cut -d'.' -f1)
    [ -z "$date" ] && date="1970-01-01 00:00:00"
    name="$f"
    files+=("file|$perms|$links|$owner|$group|$size|$date|$name")
done

# Скрытые файлы
for f in .[!.]*; do
    [ -f "$f" ] && [ "$f" != "." ] && [ "$f" != ".." ] || continue
    perms=$(stat -c "%A" "$f" 2>/dev/null || echo "?????????")
    links=$(stat -c "%h" "$f" 2>/dev/null || echo "0")
    owner=$(stat -c "%U" "$f" 2>/dev/null || echo "unknown")
    group=$(stat -c "%G" "$f" 2>/dev/null || echo "unknown")
    size=$(get_human_size "$f")
    date=$(stat -c "%y" "$f" 2>/dev/null | cut -d'.' -f1)
    [ -z "$date" ] && date="1970-01-01 00:00:00"
    name="$f"
    hidden_files+=("file|$perms|$links|$owner|$group|$size|$date|$name")
done

# --- Вывод таблиц ---
[ ${#dirs[@]} -gt 0 ] && print_table "Directories" dirs[@]
[ ${#hidden_dirs[@]} -gt 0 ] && print_table "Hidden Directories" hidden_dirs[@]
[ ${#files[@]} -gt 0 ] && print_table "Files" files[@]
[ ${#hidden_files[@]} -gt 0 ] && print_table "Hidden Files" hidden_files[@]

# Если ничего не найдено
if [ ${#dirs[@]} -eq 0 ] && [ ${#hidden_dirs[@]} -eq 0 ] && [ ${#files[@]} -eq 0 ] && [ ${#hidden_files[@]} -eq 0 ]; then
    echo "No files or directories found in current directory."
fi
