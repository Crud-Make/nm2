import { z } from "zod";

// shortcut: rotas da spec 081 ainda fora do esquema gerado; tipadas aqui com zod, trocar por `cliente` quando o contrato do back entrar
const sessao = z.object({
  clientSecret: z.string(),
  expiraEm: z.string(),
  modelo: z.string(),
  conversaId: z.string(),
});
export type SessaoDeVoz = z.infer<typeof sessao>;
export type Fala = { papel: "usuario" | "caco"; texto: string };

async function postar(caminho: string, corpo: unknown): Promise<Response> {
  const r = await fetch(`${window.location.origin}${caminho}`, {
    method: "POST",
    headers: { "Content-Type": "application/json" },
    body: JSON.stringify(corpo),
  });
  if (!r.ok) throw new Error(`${caminho}: status ${r.status}`);
  return r;
}

export async function abrirSessaoDeVoz(): Promise<SessaoDeVoz> {
  return sessao.parse(await (await postar("/v1/caco/voz/sessao", {})).json());
}

export async function rodarFerramenta(nome: string, argumentos: unknown): Promise<unknown> {
  const r = await postar("/v1/caco/voz/ferramenta", { nome, argumentos });
  return z.object({ resultado: z.unknown() }).parse(await r.json()).resultado;
}

export async function guardarFalas(falas: Fala[]): Promise<void> {
  await postar("/v1/caco/voz/falas", { falas });
}
