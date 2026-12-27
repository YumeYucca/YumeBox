// Adapted from MyGo internal/gpu/gl/shader.glsl, copyright (c) 2026
// MyGo contributors. MIT license in desktop/resources/licenses/MyGo.txt.
//
// Keep both projection modes on the same 4x4 sample grid. Inlining a
// separate loop for each at every call site stalls the D3D11 shader linker.
float localCoverage(vec2 p, vec4 rect, vec4 radii, float affine, Frame fr) {
	if (affine < 0.5)
		return rectCoverage(p, rect, radii);
	vec2 dx = dFdx(p), dy = dFdy(p);
	vec2 a = (dx + dy) * 0.5, b = (dx - dy) * 0.5;
	if (fr.persp) {
		p = localOf(fr, fr.s);
		a = localOf(fr, fr.s + vec2(0.5, 0.5)) - p;
		b = localOf(fr, fr.s + vec2(0.5, -0.5)) - p;
	}
	float reach = max(abs(a.x) + abs(a.y), abs(b.x) + abs(b.y)) * 2.0;
	float d = sdRoundRect(p, rect, radii);
	if (d < -reach) return 1.0;
	if (d > reach) return 0.0;
	float n = 0.0;
	for (int y = 0; y < 4; y++)
		for (int x = 0; x < 4; x++) {
			vec2 offset = (vec2(x, y) + vec2(0.5)) / 4.0 - vec2(0.5);
			vec2 q = fr.persp ? localOf(fr, fr.s + offset) : p + dx * offset.x + dy * offset.y;
			n += sdRoundRect(q, rect, radii) <= 0.0 ? 1.0 : 0.0;
		}
	return n / 16.0;
}
