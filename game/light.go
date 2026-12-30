package game

import (
	"math"

	rl "github.com/gen2brain/raylib-go/raylib"
)

const vertexShader = `
#version 330

in vec3 vertexPosition;
in vec2 vertexTexCoord;
in vec3 vertexNormal;

uniform mat4 mvp;
uniform mat4 matModel;

out vec2 fragTexCoord;
out vec3 fragNormal;

void main() {
    fragTexCoord = vertexTexCoord;
    fragNormal = normalize(mat3(transpose(inverse(matModel))) * vertexNormal);
    gl_Position = mvp * vec4(vertexPosition, 1.0);
}
`

const fragmentShader = `
#version 330

in vec2 fragTexCoord;
in vec3 fragNormal;

uniform sampler2D texture0;
uniform vec4 colDiffuse;

uniform vec3 lightDir;
uniform vec3 lightColor;
uniform vec3 ambientColor;

out vec4 finalColor;

void main() {
    vec4 texelColor = texture(texture0, fragTexCoord) * colDiffuse;
    vec3 normal = normalize(fragNormal);

    vec3 toSun = normalize(-lightDir);

    float ndotl = max(dot(normal, toSun), 0.0);
    float wrap = dot(normal, toSun) * 0.5 + 0.5;
    float diffuseFactor = mix(ndotl, wrap * wrap, 0.25);

    vec3 lighting = ambientColor + (lightColor * diffuseFactor);
    finalColor = vec4(texelColor.rgb * lighting, texelColor.a);
}
`

type Light struct {
	Direction   rl.Vector3
	shader      rl.Shader
	lightDirLoc int32
	sunAngle    float64
}

func NewLight(sunAngle float64) *Light {
	return &Light{
		sunAngle: sunAngle,
	}
}

func (l *Light) Load() {
	shader := rl.LoadShaderFromMemory(vertexShader, fragmentShader)

	lightColorLoc := rl.GetShaderLocation(shader, "lightColor")
	ambientColorLoc := rl.GetShaderLocation(shader, "ambientColor")

	rl.SetShaderValue(shader, lightColorLoc, []float32{1.05, 1.0, 0.92}, rl.ShaderUniformVec3)
	rl.SetShaderValue(shader, ambientColorLoc, []float32{0.24, 0.28, 0.36}, rl.ShaderUniformVec3)

	l.lightDirLoc = rl.GetShaderLocation(shader, "lightDir")
	l.shader = shader
}

func (l *Light) Update(dt float32) {
	l.Direction = rl.Vector3Normalize(rl.NewVector3(
		float32(math.Cos(l.sunAngle)),
		-0.65,
		float32(math.Sin(l.sunAngle)),
	))
	rl.SetShaderValue(l.shader, l.lightDirLoc, []float32{l.Direction.X, l.Direction.Y, l.Direction.Z}, rl.ShaderUniformVec3)

	l.sunAngle += float64(dt) / 10
}

func (l *Light) Unload() {
	rl.UnloadShader(l.shader)
}
