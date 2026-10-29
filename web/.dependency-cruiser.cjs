// Fronteiras do front (decisão 005): mão única app → features → ui / api / tempo-real.
// Uma feature não importa outra; quem junta duas features é a rota. De fora, só pela index.ts da feature.
/** @type {import('dependency-cruiser').IConfiguration} */
module.exports = {
  forbidden: [
    {
      name: "feature-nao-importa-outra-feature",
      comment:
        "Quem junta duas features é a rota (app), nunca outra feature. mocks.ts é reuso de teste e dev.",
      severity: "error",
      from: { path: "^src/features/([^/]+)/" },
      to: { path: "^src/features/", pathNot: ["^src/features/$1/", "/mocks\\.ts$"] },
    },
    {
      name: "feature-so-pela-porta",
      comment:
        "De fora, só a index.ts (inclusive a de subpastas) e o mocks.ts, que o app monta no modo mock.",
      severity: "error",
      from: { path: "^src/(?!features/)" },
      to: { path: "^src/features/[^/]+/", pathNot: "/(index|mocks)\\.ts$" },
    },
    {
      name: "mao-unica-sem-volta",
      comment: "ui, api e tempo-real são a base: não importam features nem app.",
      severity: "error",
      from: { path: "^src/(ui|api|tempo-real)/" },
      to: { path: "^src/(app|features)/" },
    },
    {
      name: "feature-nao-importa-app",
      comment: "A feature não conhece as rotas que a usam.",
      severity: "error",
      from: { path: "^src/features/" },
      to: { path: "^src/app/" },
    },
    {
      name: "sem-dependencia-circular",
      severity: "error",
      from: {},
      to: { circular: true },
    },
  ],
  options: {
    doNotFollow: { path: "node_modules" },
    includeOnly: "^src/",
    tsPreCompilationDeps: true,
    tsConfig: { fileName: "tsconfig.json" },
    enhancedResolveOptions: { extensions: [".ts", ".tsx", ".js", ".jsx", ".json"] },
  },
};
