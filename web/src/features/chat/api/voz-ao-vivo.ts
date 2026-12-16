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

export type Uso = {
  entradaTexto: number;
  entradaAudio: number;
  cacheTexto: number;
  cacheAudio: number;
  saidaTexto: number;
  saidaAudio: number;
};

// o servidor aceita até 50 falas por envio; o uso vai só no último, para o custo da sessão contar uma vez
export async function guardarFalas(falas: Fala[], uso?: Uso): Promise<void> {
  for (let i = 0; i < falas.length; i += 50) {
    const ultimo = i + 50 >= falas.length;
    const r = await cliente.POST("/v1/caco/voz/falas", {
      body: { falas: falas.slice(i, i + 50), ...(ultimo && uso ? { uso } : {}) },
    });
    if (!r.response.ok) exigir(r, "guardar a conversa por voz");
  }
}

// avisa o fim da ligação depois do último guardarFalas; o Caco grava o resumo em segundo plano (3 falas ou mais)
export async function encerrarVoz(sessao: string, falas: number): Promise<void> {
  const r = await cliente.POST("/v1/caco/voz/encerrada", { body: { sessao, falas } });
  if (!r.response.ok) exigir(r, "resumir a conversa por voz");
}
