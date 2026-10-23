// gera os tipos do contrato; `format: binary` vira Blob para o upload multipart aceitar File sem cast
import { writeFile } from "node:fs/promises";

import openapiTS, { astToString } from "openapi-typescript";
import ts from "typescript";

const BLOB = ts.factory.createTypeReferenceNode("Blob");

const ast = await openapiTS(new URL("../../contrato/openapi.yaml", import.meta.url), {
  transform(schema) {
    if (schema.format === "binary") return BLOB;
  },
});
await writeFile(new URL("../src/api/esquema.d.ts", import.meta.url), astToString(ast));
