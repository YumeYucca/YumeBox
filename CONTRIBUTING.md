## Contributing to YumeBox

### Code Style

Please use `Android Studio` or `Intellij IDEA` to open the project and use the project code style profile.

`File` -> `Settings` -> `Editor` -> `Code Style` -> `C/C++ and Kotlin` -> `Scheme` -> `Project`

### Miuix glass and scrolling

Follow the [Glass Component demo](https://github.com/compose-miuix-ui/miuix/blob/v0.9.5-rc06/example/shared/src/commonMain/kotlin/GlassPage.kt) and [page scroll modifiers](https://github.com/compose-miuix-ui/miuix/blob/v0.9.5-rc06/example/shared/src/commonMain/kotlin/utils/PageUtils.kt) for the version pinned in the catalog.

- The top bar samples the page body, including scrolling tabs. Keep one shared tab row outside horizontal page transitions but inside the body capture. Follow the active list's vertical position, including overscroll. Never sample a layer that records the control itself.
- Use the visible list or grid for both the bar and its menu anchor. Let Miuix handle drag, fling and spring motion. A restored page or a jump to the first item may deliver no scroll deltas.
- On a device, drag up slowly, fling back, then jump to the top. The tabs must move with the first card, the large title must return and the buttons must stop floating. Switch tabs both ways: only the content should slide, not the tab strip. Repeat after switching groups, sorting by latency, and opening split view. Check that no previous page appears through the glass.

### License

Contributing to YumeBox that assumes you allow code to be merged into closed-source branch of YumeBox. Other terms
follow the [AGPLv3](https://www.gnu.org/licenses/agpl-3.0.html)
