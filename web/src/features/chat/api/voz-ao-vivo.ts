import { cliente } from "@/api/cliente";
import { exigir } from "@/api/erro";

export type Fala = { papel: "usuario" | "caco"; texto: string };

export async function abrirSessaoDeVoz() {
  return exigir(await cliente.POST("/v1/caco/voz/sessao"), "abrir a conversa por voz");
}

export async function rodarFerramenta(nome: string, argumentos: Record<string, unknown>) {
  const r = await cliente.POST("/v1/caco/voz/ferramenta", { body: { nome, argumentos } });
  return exigir(r, "rodar a ferramenta do Caco").resultado;
}

// o servidor aceita até 50 falas por envio
export async function guardarFalas(falas: Fala[]): Promise<void> {
  for (let i = 0; i < falas.length; i += 50) {
    const r = await cliente.POST("/v1/caco/voz/falas", { body: { falas: falas.slice(i, i + 50) } });
    if (!r.response.ok) exigir(r, "guardar a conversa por voz");
  }
}
