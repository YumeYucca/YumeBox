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

internal val ZhHansYumeStrings_ProfilesVM: YumeStrings_ProfilesVM =
    YumeStrings_ProfilesVM(
        Message =
            YumeStrings_ProfilesVM_Message(
                ProfileAdded = "配置已添加：%s",
                AddFailed = "添加配置失败：%s",
                ProfileDeleted = "配置已删除",
                DeleteFailed = "删除配置失败：%s",
                ProfileUpdated = "配置已更新：%s",
                UpdateFailed = "更新配置失败：%s",
                ToggleFailed = "切换状态失败：%s",
                ProvidersPartial = "配置已保存，%d 个外部资源失败：%s",
                ProvidersUndiscovered = "配置已保存，但未能识别外部资源列表",
            ),
        Progress =
            YumeStrings_ProfilesVM_Progress(
                Preparing = "准备下载",
                Verifying = "正在验证配置",
                ImportComplete = "导入完成",
            ),
        Error = YumeStrings_ProfilesVM_Error(ProfileNotExist = "配置不存在"),
    )

internal val ZhYumeStrings_ProfilesVM: YumeStrings_ProfilesVM =
    YumeStrings_ProfilesVM(
        Message =
            YumeStrings_ProfilesVM_Message(
                ProfileAdded = "設定檔已新增：%s",
                AddFailed = "新增設定檔失敗：%s",
                ProfileDeleted = "設定檔已刪除",
                DeleteFailed = "刪除設定檔失敗：%s",
                ProfileUpdated = "設定檔已更新：%s",
                UpdateFailed = "更新設定檔失敗：%s",
                ToggleFailed = "切換狀態失敗：%s",
                ProvidersPartial = "設定檔已儲存，%d 個外部資源失敗：%s",
                ProvidersUndiscovered = "設定檔已儲存，但未能識別外部資源列表",
            ),
        Progress =
            YumeStrings_ProfilesVM_Progress(
                Preparing = "準備下載",
                Verifying = "正在驗證設定",
                ImportComplete = "匯入完成",
            ),
        Error = YumeStrings_ProfilesVM_Error(ProfileNotExist = "設定檔不存在"),
    )

internal val EnYumeStrings_ProfilesVM: YumeStrings_ProfilesVM =
    YumeStrings_ProfilesVM(
        Message =
            YumeStrings_ProfilesVM_Message(
                ProfileAdded = "Profile added: %s",
                AddFailed = "Add profile failed: %s",
                ProfileDeleted = "Profile deleted",
                DeleteFailed = "Delete profile failed: %s",
                ProfileUpdated = "Profile updated: %s",
                UpdateFailed = "Update profile failed: %s",
                ToggleFailed = "Toggle state failed: %s",
                ProvidersPartial = "Profile saved; %d external resources failed: %s",
                ProvidersUndiscovered = "Profile saved, but external resource list was not recognized",
            ),
        Progress =
            YumeStrings_ProfilesVM_Progress(
                Preparing = "Preparing download",
                Verifying = "Verifying configuration",
                ImportComplete = "Import complete",
            ),
        Error = YumeStrings_ProfilesVM_Error(ProfileNotExist = "Profile does not exist"),
    )

internal val JaYumeStrings_ProfilesVM: YumeStrings_ProfilesVM =
    YumeStrings_ProfilesVM(
        Message =
            YumeStrings_ProfilesVM_Message(
                ProfileAdded = "プロファイルを追加しました: %s",
                AddFailed = "プロファイルの追加に失敗しました: %s",
                ProfileDeleted = "プロファイルを削除しました",
                DeleteFailed = "プロファイルの削除に失敗しました: %s",
                ProfileUpdated = "プロファイルを更新しました: %s",
                UpdateFailed = "プロファイルの更新に失敗しました: %s",
                ToggleFailed = "状態の切り替えに失敗しました: %s",
                ProvidersPartial = "プロファイルを保存しました.外部リソース %d 件が失敗: %s",
                ProvidersUndiscovered = "プロファイルを保存しましたが、外部リソース一覧を認識できませんでした",
            ),
        Progress =
            YumeStrings_ProfilesVM_Progress(
                Preparing = "ダウンロードを準備中",
                Verifying = "設定を検証中",
                ImportComplete = "インポート完了",
            ),
        Error = YumeStrings_ProfilesVM_Error(ProfileNotExist = "プロファイルが存在しません"),
    )

internal val RuYumeStrings_ProfilesVM: YumeStrings_ProfilesVM =
    YumeStrings_ProfilesVM(
        Message =
            YumeStrings_ProfilesVM_Message(
                ProfileAdded = "Профиль добавлен: %s",
                AddFailed = "Не удалось добавить профиль: %s",
                ProfileDeleted = "Профиль удалён",
                DeleteFailed = "Не удалось удалить профиль: %s",
                ProfileUpdated = "Профиль обновлён: %s",
                UpdateFailed = "Не удалось обновить профиль: %s",
                ToggleFailed = "Не удалось переключить состояние: %s",
                ProvidersPartial = "Профиль сохранён; %d внешних ресурсов не загрузились: %s",
                ProvidersUndiscovered = "Профиль сохранён, но список внешних ресурсов не распознан",
            ),
        Progress =
            YumeStrings_ProfilesVM_Progress(
                Preparing = "Подготовка загрузки",
                Verifying = "Проверка конфигурации",
                ImportComplete = "Импорт завершён",
            ),
        Error = YumeStrings_ProfilesVM_Error(ProfileNotExist = "Профиль не существует"),
    )
