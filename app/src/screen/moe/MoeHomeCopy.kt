/*
 * This file is part of YumeBox.
 *
 * YumeBox is free software: you can redistribute it and/or modify
 * it under the terms of the GNU Affero General Public License as
 * published by the Free Software Foundation, either version 3 of the
 * License.
 */

@file:Suppress("FunctionName")

package com.github.yumeyucca.yumebox.screen.moe

import androidx.compose.animation.animateColorAsState
import androidx.compose.animation.core.tween
import androidx.compose.foundation.layout.*
import androidx.compose.runtime.Composable
import androidx.compose.runtime.State
import androidx.compose.runtime.derivedStateOf
import androidx.compose.runtime.getValue
import androidx.compose.runtime.remember
import androidx.compose.ui.Modifier
import androidx.compose.ui.graphics.Color
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.ui.text.style.TextAlign
import androidx.compose.ui.text.style.TextOverflow
import com.github.yumeyucca.yumebox.presentation.component.*
import com.github.yumeyucca.yumebox.presentation.theme.AppTheme
import java.util.*

@Composable
internal fun MoeHomeCopyBlock(
    nowState: State<Long>,
    quoteText: String,
    quoteAuthor: String,
    greetingColor: Color,
    color: Color,
    modifier: Modifier = Modifier,
    launchContent: @Composable (() -> Unit)? = null,
) {
    val greeting by remember(nowState) { derivedStateOf { moeGreetingText(nowState.value) } }
    val animatedColor by animateColorAsState(greetingColor, tween(240), label = "moe_greeting_color")
    Column(modifier, Arrangement.spacedBy(MoeUi.Quote.contentGap)) {
        AppText(
            text = greeting,
            color = animatedColor,
            style = AppTheme.type.title1,
            fontWeight = FontWeight.Bold,
            fontSize = MoeUi.Quote.greetingSize,
            lineHeight = MoeUi.Quote.greetingLineHeight,
            maxLines = 1,
            overflow = TextOverflow.Clip,
        )
        Column(
            modifier = Modifier.fillMaxWidth().padding(top = MoeUi.Quote.quoteTopGap),
            verticalArrangement = Arrangement.spacedBy(MoeUi.Quote.authorTopGap),
        ) {
            AppText(
                text = quoteText,
                color = color.copy(alpha = 0.88f),
                style = AppTheme.type.title2,
                fontWeight = FontWeight.Medium,
                fontSize = MoeUi.Quote.textSize,
                lineHeight = MoeUi.Quote.lineHeight,
                softWrap = true,
                maxLines = 2,
                overflow = TextOverflow.Clip,
            )
            if (quoteAuthor.isNotBlank()) {
                AppText(
                    text = "— $quoteAuthor",
                    modifier = Modifier.fillMaxWidth(),
                    color = color.copy(alpha = MoeUi.Quote.authorAlpha),
                    style = AppTheme.type.footnote1,
                    fontWeight = FontWeight.Medium,
                    fontSize = MoeUi.Quote.authorSize,
                    textAlign = TextAlign.End,
                    maxLines = 1,
                    overflow = TextOverflow.Ellipsis,
                )
            }
        }
        launchContent?.let { content ->
            Box(Modifier.fillMaxWidth().padding(top = MoeUi.Hero.launchTopGap)) { content() }
        }
    }
}

private fun moeGreetingText(nowMillis: Long): String {
    val hour = Calendar.getInstance().apply { timeInMillis = nowMillis }.get(Calendar.HOUR_OF_DAY)
    return when (hour) {
        in 5..11 -> "Good morning"
        in 12..17 -> "Good afternoon"
        in 18..23 -> "Good evening"
        else -> "Good night"
    }
}
