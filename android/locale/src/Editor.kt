/*
 * This file is part of YumeBox.
 *
 * YumeBox is free software: you can redistribute it and/or modify
 * it under the terms of the GNU Affero General Public License as
 * published by the Free Software Foundation, either version 3 of the
 * License.
 *
 * This program is distributed in the hope that it will be useful,
 * but WITHOUT ANY WARRANTY; without even the implied warranty of
 * MERCHANTABILITY or FITNESS FOR A PARTICULAR PURPOSE. See the
 * GNU Affero General Public License for more details.
 *
 * You should have received a copy of the GNU Affero General Public License
 * along with this program. If not, see <https://www.gnu.org/licenses/>.
 *
 * Copyright (c)  YumeYucca 2025 - Present
 *
 */

package com.github.yumeyucca.yumebox.core.locale

internal val ZhHansYumeStrings_Editor: YumeStrings_Editor =
    YumeStrings_Editor(
        Title =
            YumeStrings_Editor_Title(
                Config = "编辑配置",
                Preview = "配置预览",
                RuntimeConfig = "运行时配置",
                RuntimeConfigPreview = "预览运行时配置",
                Override = "编辑覆写配置",
                Profile = "编辑订阅配置",
            ),
        Action =
            YumeStrings_Editor_Action(
                Format = "格式化",
                Save = "保存",
                Undo = "撤销",
                Redo = "重做",
                FontSize = "字体大小",
                Cut = "剪切",
                Copy = "复制",
                Paste = "粘贴",
                SelectAll = "全选",
                Search = "查找",
            ),
        Menu =
            editorMenu(
                "更多",
                "已展开",
                "已折叠",
                "换行",
                "行号",
                "语言",
                "纯文本",
                "剪切",
                "复制",
                "粘贴",
                "全选",
                "自动填充",
                "光标",
                "选区起点",
                "选区终点",
            ),
        Search = editorSearch("查找中", "无匹配", "上一处", "下一处", "关闭", "查找"),
        Message =
            YumeStrings_Editor_Message(
                FormatSuccess = "格式化成功",
                FormatSkipped = "格式化失败或无需格式化",
                SaveFailed = "保存失败",
                RuntimeConfigFailed = "无法生成运行时配置，请检查配置文件和覆写",
            ),
        Discard =
            YumeStrings_Editor_Discard(
                Title = "未保存的修改",
                Summary = "当前有未保存的修改，确定要放弃吗",
                Confirm = "放弃",
            ),
        JsonSubtitle = "使用 JSON 格式编辑",
    )

internal val ZhYumeStrings_Editor: YumeStrings_Editor =
    YumeStrings_Editor(
        Title =
            YumeStrings_Editor_Title(
                Config = "編輯設定",
                Preview = "設定預覽",
                RuntimeConfig = "執行階段設定",
                RuntimeConfigPreview = "預覽執行階段設定",
                Override = "編輯覆寫設定",
                Profile = "編輯訂閱設定",
            ),
        Action =
            YumeStrings_Editor_Action(
                Format = "格式化",
                Save = "儲存",
                Undo = "復原",
                Redo = "重做",
                FontSize = "字型大小",
                Cut = "剪下",
                Copy = "複製",
                Paste = "貼上",
                SelectAll = "全選",
                Search = "尋找",
            ),
        Menu =
            editorMenu(
                "更多",
                "已展開",
                "已摺疊",
                "換行",
                "行號",
                "語言",
                "純文字",
                "剪下",
                "複製",
                "貼上",
                "全選",
                "自動填入",
                "游標",
                "選取起點",
                "選取終點",
            ),
        Search = editorSearch("尋找中", "無相符項目", "上一處", "下一處", "關閉", "尋找"),
        Message =
            YumeStrings_Editor_Message(
                FormatSuccess = "格式化成功",
                FormatSkipped = "格式化失敗或無需格式化",
                SaveFailed = "儲存失敗",
                RuntimeConfigFailed = "無法產生執行階段設定，請檢查設定檔和覆寫",
            ),
        Discard =
            YumeStrings_Editor_Discard(
                Title = "未儲存的修改",
                Summary = "目前有未儲存的修改，確定要放棄嗎",
                Confirm = "放棄",
            ),
        JsonSubtitle = "使用 JSON 格式編輯",
    )

internal val EnYumeStrings_Editor: YumeStrings_Editor =
    YumeStrings_Editor(
        Title =
            YumeStrings_Editor_Title(
                Config = "Edit configuration",
                Preview = "Configuration preview",
                RuntimeConfig = "Runtime config",
                RuntimeConfigPreview = "Preview of runtime config",
                Override = "Edit override configuration",
                Profile = "Edit profile configuration",
            ),
        Action =
            YumeStrings_Editor_Action(
                Format = "Format",
                Save = "Save",
                Undo = "Undo",
                Redo = "Redo",
                FontSize = "Font size",
                Cut = "Cut",
                Copy = "Copy",
                Paste = "Paste",
                SelectAll = "Select all",
                Search = "Find",
            ),
        Menu =
            editorMenu(
                "More",
                "Expanded",
                "Collapsed",
                "Word wrap",
                "Line numbers",
                "Language",
                "Plain text",
                "Cut",
                "Copy",
                "Paste",
                "Select All",
                "AutoFill",
                "Cursor",
                "Selection start",
                "Selection end",
            ),
        Search = editorSearch("Searching", "No matches", "Previous", "Next", "Close", "Find"),
        Message =
            YumeStrings_Editor_Message(
                FormatSuccess = "Formatted",
                FormatSkipped = "Formatting failed or no changes were needed",
                SaveFailed = "Save failed",
                RuntimeConfigFailed = "Couldn’t generate the runtime config. Check the profile and its overrides.",
            ),
        Discard =
            YumeStrings_Editor_Discard(
                Title = "Unsaved changes",
                Summary = "There are unsaved changes. Discard them",
                Confirm = "Discard",
            ),
        JsonSubtitle = "Edit as JSON",
    )

internal val JaYumeStrings_Editor: YumeStrings_Editor =
    YumeStrings_Editor(
        Title =
            YumeStrings_Editor_Title(
                Config = "設定を編集",
                Preview = "設定プレビュー",
                RuntimeConfig = "実行時設定",
                RuntimeConfigPreview = "プレビュー（実行時設定）",
                Override = "オーバーライド設定を編集",
                Profile = "プロファイル設定を編集",
            ),
        Action =
            YumeStrings_Editor_Action(
                Format = "整形",
                Save = "保存",
                Undo = "元に戻す",
                Redo = "やり直す",
                FontSize = "文字サイズ",
                Cut = "切り取り",
                Copy = "コピー",
                Paste = "貼り付け",
                SelectAll = "すべて選択",
                Search = "検索",
            ),
        Menu =
            editorMenu(
                "その他",
                "展開",
                "折りたたみ",
                "行の折り返し",
                "行番号",
                "言語",
                "プレーンテキスト",
                "切り取り",
                "コピー",
                "貼り付け",
                "すべて選択",
                "自動入力",
                "カーソル",
                "選択範囲の始点",
                "選択範囲の終点",
            ),
        Search = editorSearch("検索中", "一致なし", "前へ", "次へ", "閉じる", "検索"),
        Message =
            YumeStrings_Editor_Message(
                FormatSuccess = "整形しました",
                FormatSkipped = "整形に失敗したか、変更は不要です",
                SaveFailed = "保存に失敗しました",
                RuntimeConfigFailed = "実行時設定を生成できません。設定ファイルと上書き設定を確認してください。",
            ),
        Discard =
            YumeStrings_Editor_Discard(
                Title = "未保存の変更",
                Summary = "未保存の変更があります.破棄しますか",
                Confirm = "破棄",
            ),
        JsonSubtitle = "JSON 形式で編集",
    )

internal val RuYumeStrings_Editor: YumeStrings_Editor =
    YumeStrings_Editor(
        Title =
            YumeStrings_Editor_Title(
                Config = "Изменить конфигурацию",
                Preview = "Предпросмотр конфигурации",
                RuntimeConfig = "Итоговая конфигурация",
                RuntimeConfigPreview = "Предпросмотр итоговой конфигурации",
                Override = "Изменить переопределение",
                Profile = "Изменить профиль",
            ),
        Action =
            YumeStrings_Editor_Action(
                Format = "Форматировать",
                Save = "Сохранить",
                Undo = "Отменить",
                Redo = "Повторить",
                FontSize = "Размер шрифта",
                Cut = "Вырезать",
                Copy = "Копировать",
                Paste = "Вставить",
                SelectAll = "Выбрать всё",
                Search = "Найти",
            ),
        Menu =
            editorMenu(
                "Ещё",
                "Развёрнуто",
                "Свёрнуто",
                "Перенос строк",
                "Номера строк",
                "Язык",
                "Обычный текст",
                "Вырезать",
                "Копировать",
                "Вставить",
                "Выбрать все",
                "Автозаполнение",
                "Курсор",
                "Начало выделения",
                "Конец выделения",
            ),
        Search = editorSearch("Поиск", "Нет совпадений", "Назад", "Далее", "Закрыть", "Найти"),
        Message =
            YumeStrings_Editor_Message(
                FormatSuccess = "Форматирование выполнено",
                FormatSkipped = "Форматирование не удалось или не требуется",
                SaveFailed = "Ошибка сохранения",
                RuntimeConfigFailed = "Не удалось создать итоговую конфигурацию. Проверьте профиль и переопределения.",
            ),
        Discard =
            YumeStrings_Editor_Discard(
                Title = "Несохранённые изменения",
                Summary = "Есть несохранённые изменения. Отменить их",
                Confirm = "Отменить",
            ),
        JsonSubtitle = "Редактировать в формате JSON",
    )

private fun editorMenu(
    more: String,
    expanded: String,
    collapsed: String,
    wordWrap: String,
    lineNumbers: String,
    language: String,
    plainText: String,
    cut: String,
    copy: String,
    paste: String,
    selectAll: String,
    autofill: String,
    caret: String,
    selectionStart: String,
    selectionEnd: String,
): YumeStrings_Editor_Menu =
    YumeStrings_Editor_Menu(
        More = more,
        Expanded = expanded,
        Collapsed = collapsed,
        WordWrap = wordWrap,
        LineNumbers = lineNumbers,
        Language = language,
        PlainText = plainText,
        Cut = cut,
        Copy = copy,
        Paste = paste,
        SelectAll = selectAll,
        Autofill = autofill,
        Caret = caret,
        SelectionStart = selectionStart,
        SelectionEnd = selectionEnd,
    )

private fun editorSearch(
    searching: String,
    noMatches: String,
    previous: String,
    next: String,
    close: String,
    placeholder: String,
): YumeStrings_Editor_Search =
    YumeStrings_Editor_Search(
        Searching = searching,
        NoMatches = noMatches,
        Previous = previous,
        Next = next,
        Close = close,
        Placeholder = placeholder,
        MatchCount = "%1\$d / %2\$d",
    )
