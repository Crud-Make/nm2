import { describe, expect, it } from "vitest";

import { nomesDiferem } from "./formatacao";
import { erroDaFoto } from "./foto";

describe("regras da foto e do nome", () => {
  it("aponta os dois nomes só quando o lido difere", () => {
    expect(nomesDiferem("Maria Souza", "Maria Sousa")).toBe(true);
    expect(nomesDiferem("Maria Souza", " maria souza ")).toBe(false);
    expect(nomesDiferem("Maria Souza", undefined)).toBe(false);
  });

  it("aceita jpeg, png e heic até 8 MB", () => {
    expect(erroDaFoto(arquivo("a.png", "image/png", 100))).toBeUndefined();
    expect(erroDaFoto(arquivo("a.heic", "", 100))).toBeUndefined();
    expect(erroDaFoto(arquivo("a.gif", "image/gif", 100))).toContain("JPEG");
    expect(erroDaFoto(arquivo("a.png", "image/png", 8 * 1024 * 1024 + 1))).toContain("8 MB");
  });
});

function arquivo(nome: string, type: string, size: number): File {
  const file = new File(["x"], nome, { type });
  Object.defineProperty(file, "size", { value: size });
  return file;
}
