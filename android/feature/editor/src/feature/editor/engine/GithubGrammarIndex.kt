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

package com.github.yumeyucca.yumebox.feature.editor.engine

internal data class GithubGrammar(val name: String?, val scope: String, val path: String)

/** 供高亮器按 scope、语言名和文件后缀查找语法，不在这里读取 grammar。 */
internal object GithubGrammarIndex {
    private val byScope = mutableMapOf<String, GithubGrammar>()
    private val byAlias = mutableMapOf<String, GithubGrammar>()
    private val bySuffix = mutableMapOf<String, GithubGrammar>()
    private val byFilename = mutableMapOf<String, GithubGrammar>()
    val languages: List<String>

    init {
        loadGrammarTable(byScope, byAlias, bySuffix, byFilename)
        languages = buildList {
            byScope.values.mapNotNullTo(this) { it.name }
            sort()
            add("plaintext")
        }
    }

    fun forFile(path: String): GithubGrammar? {
        val base = path.trim().substringAfterLast('/').substringAfterLast('\\')
        val lower = base.lowercase()
        byFilename[lower]?.let {
            return it
        }
        var dot = lower.indexOf('.')
        while (dot >= 0) {
            bySuffix[lower.substring(dot + 1)]?.let {
                return it
            }
            dot = lower.indexOf('.', dot + 1)
        }
        return null
    }

    fun forHint(hint: String?): GithubGrammar? {
        val value = hint?.trim() ?: return null
        val key = value.lowercase().removePrefix(".")
        return byScope[value] ?: byAlias[key] ?: bySuffix[key] ?: forFile(value)
    }

    fun forScope(scope: String): GithubGrammar? = byScope[scope]
}
