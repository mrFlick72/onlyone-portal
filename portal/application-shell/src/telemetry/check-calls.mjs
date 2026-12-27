// Telemetry reports a call that is not in calls.json as "unknown": production-build runs this, so whoever adds a call
// finds out here (docs/adr/0003). It reads the paths in the code, so a fetch has to have its path written in the fetch
// itself, or in a constant or function of the same file: `${baseUrl}/api/plan/${planId}`.
import {globSync, readFileSync} from "node:fs"
import {fileURLToPath} from "node:url"

const src = fileURLToPath(new URL("../", import.meta.url))
const listed = JSON.parse(readFileSync(`${src}telemetry/calls.json`, "utf8")).map(path => path.replace(/\{[^}]*}/g, "{}"))

/** Fetched by the jose library, from the address in the openid configuration. */
const IN_A_LIBRARY = ["/oauth2/jwks"]

const problems = []
const made = new Set(IN_A_LIBRARY)
const pathsIn = code => [...code.matchAll(/`\$\{\w+(?:\.\w+)?}(\/(?:[^`$?]|\$\{[^}]*})*)/g)].map(([, path]) => path.replace(/\$\{[^}]*}/g, "{}"))

for (const file of globSync("**/*.{ts,tsx}", {cwd: src, exclude: path => path.includes("node_modules")})) {
    const code = readFileSync(src + file, "utf8")
    for (const [, argument] of code.matchAll(/\bfetch\(\s*([^\n]*)/g)) {
        const name = /^\w+/.exec(argument)?.[0]
        // up to the next declaration: a function can choose between two paths
        const written = name ? new RegExp(`(?:const|let) ${name} = ([\\s\\S]*?)(?=\\n\\s*(?:export|const|let|function|await)\\b|$)`).exec(code)?.[1] ?? "" : argument
        const paths = pathsIn(written)
        if (paths.length === 0) {
            problems.push(`${file}: cannot read the path of fetch(${argument}`)
        }
        paths.forEach(path => made.add(path))
    }
}
problems.push(
    ...[...made].filter(path => !listed.includes(path)).map(path => `not in telemetry/calls.json: ${path}`),
    ...listed.filter(path => !made.has(path)).map(path => `in telemetry/calls.json, but no code calls it: ${path}`)
)
if (problems.length > 0) {
    console.error(problems.join("\n"))
    process.exit(1)
}
console.log(`telemetry knows all ${made.size} calls`)
