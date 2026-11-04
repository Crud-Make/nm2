import { useRef, useState } from "react";

import { Button } from "@/ui/button";

import { motivoDoErro, usePerguntarIaJuridica } from "../api/ia";
import { Balao, type Mensagem } from "./balao";
import { ACEITOS, lerAnexo } from "./ler-anexo";

// a conversa vive só na memória da tela (spec 034, A DEFINIR 11); vão as últimas 12
const MAXIMO_DO_HISTORICO = 12;

interface Anexo {
  nome: string;
  texto: string;
}

export function AbaIaJuridica() {
  const [mensagens, setMensagens] = useState<Mensagem[]>([]);
  const [entrada, setEntrada] = useState("");
  const [anexo, setAnexo] = useState<Anexo | null>(null);
  const [lendo, setLendo] = useState(false);
  const [aviso, setAviso] = useState<string | null>(null);
  const arquivo = useRef<HTMLInputElement>(null);
  const perguntar = usePerguntarIaJuridica();

  const anexar = async (f: File) => {
    setLendo(true);
    setAviso(null);
    const r = await lerAnexo(f);
    setLendo(false);
    if (r.ok) setAnexo({ nome: r.nome, texto: r.texto });
    else setAviso(r.motivo);
  };

  const enviar = async () => {
    const texto = entrada.trim();
    if (texto === "") {
      setAviso("Escreva sua pergunta.");
      return;
    }
    const historico = mensagens.slice(-MAXIMO_DO_HISTORICO);
    setMensagens([...mensagens, { papel: "usuario", texto }]);
    setEntrada("");
    setAviso(null);
    try {
      const r = await perguntar.mutateAsync({ mensagem: texto, historico, anexo });
      setMensagens((atual) => [...atual, { papel: "assistente", texto: r.resposta }]);
      // o anexo vale só para a pergunta em que foi enviado
      setAnexo(null);
    } catch (erro) {
      setMensagens(mensagens);
      setEntrada(texto);
      setAviso(motivoDoErro(erro));
    }
  };

  return (
    <section className="flex h-[calc(100vh-19rem)] min-h-[420px] flex-col rounded-lg border">
      <div className="min-h-0 flex-1 space-y-4 overflow-y-auto p-4">
        {mensagens.length === 0 ? (
          <div className="flex h-full flex-col items-center justify-center gap-1 px-6 text-center">
            <p className="text-sm font-medium">IA Jurídica</p>
            <p className="max-w-sm text-sm text-muted-foreground">
              Tire dúvidas sobre um caso, anexe uma sentença para resumir, peça para melhorar a
              redação de uma peça. Ela não cita jurisprudência — para isso, use a Fundamentação.
            </p>
          </div>
        ) : (
          mensagens.map((m, i) => <Balao key={i} m={m} />)
        )}
        {perguntar.isPending && <p className="text-xs text-muted-foreground">Pensando…</p>}
      </div>

      {aviso !== null && (
        <p role="alert" className="mx-4 mb-2 text-sm text-destructive">
          {aviso}
        </p>
      )}

      <div className="space-y-2 border-t p-3">
        {anexo !== null && (
          <div className="flex items-center gap-2 rounded-md bg-muted px-2.5 py-2 text-xs">
            <span className="min-w-0 flex-1 truncate">{anexo.nome}</span>
            <span className="tabular-nums text-muted-foreground">
              {anexo.texto.length.toLocaleString("pt-BR")} car.
            </span>
            <button
              type="button"
              aria-label="Tirar anexo"
              onClick={() => setAnexo(null)}
              className="text-muted-foreground hover:text-foreground"
            >
              ×
            </button>
          </div>
        )}
        <div className="flex items-end gap-2">
          <input
            ref={arquivo}
            type="file"
            accept={ACEITOS}
            aria-label="Arquivo do anexo"
            className="hidden"
            onChange={(e) => {
              const f = e.target.files?.[0];
              if (f) void anexar(f);
              e.target.value = "";
            }}
          />
          <Button
            variante="contorno"
            className="h-9 shrink-0"
            disabled={lendo}
            onClick={() => arquivo.current?.click()}
          >
            {lendo ? "Lendo…" : "Anexar"}
          </Button>
          <textarea
            aria-label="Pergunta"
            value={entrada}
            onChange={(e) => setEntrada(e.target.value)}
            onKeyDown={(e) => {
              if (e.key === "Enter" && !e.shiftKey) {
                e.preventDefault();
                void enviar();
              }
            }}
            placeholder="Pergunte alguma coisa, ou anexe um documento…"
            rows={1}
            className="max-h-32 min-h-9 flex-1 resize-none rounded-md border bg-background px-3 py-2 text-sm"
          />
          <Button className="h-9 shrink-0" disabled={perguntar.isPending} onClick={enviar}>
            Enviar
          </Button>
        </div>
        <div className="flex items-center justify-between text-xs text-muted-foreground">
          <p>Não cita jurisprudência. Confira sempre artigo citado de memória.</p>
          {mensagens.length > 0 && (
            <button
              type="button"
              onClick={() => {
                setMensagens([]);
                setAviso(null);
                setAnexo(null);
              }}
              className="hover:text-foreground"
            >
              Limpar conversa
            </button>
          )}
        </div>
      </div>
    </section>
  );
}
