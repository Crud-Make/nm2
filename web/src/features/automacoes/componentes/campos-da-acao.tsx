import { Input } from "@/ui/input";
import { Label } from "@/ui/label";

import type { Acao } from "../api/automacoes";
import { useDestinos, useTemplatesAprovados } from "../api/opcoes";
import { CAMPO, Escolha } from "./campo";

interface Props {
  n: number;
  acao: Acao;
  invalido: boolean;
  aoMudar: (a: Acao) => void;
}

export function CamposDaAcao({ n, acao: a, invalido, aoMudar }: Props) {
  const id = `regra-acao-${n}`;
  if (a.tipo === "mandar_mensagem") return <Mensagem {...{ n, acao: a, invalido, aoMudar }} />;
  if (a.tipo === "avisar_sistema") return <Destino {...{ n, acao: a, invalido, aoMudar }} />;
  if (a.tipo === "por_etiqueta") {
    return (
      <Input
        aria-label={`Etiquetas da ação ${n} (separe com vírgula)`}
        aria-invalid={invalido}
        list="regra-etiquetas"
        placeholder="Etiquetas, separadas por vírgula"
        defaultValue={(a.etiquetas ?? []).join(", ")}
        onChange={(e) => aoMudar({ ...a, etiquetas: separar(e.target.value) })}
      />
    );
  }
  const campo = a.tipo === "deixar_nota" ? "nota" : "motivo";
  return (
    <Input
      id={id}
      aria-label={a.tipo === "deixar_nota" ? `Nota da ação ${n}` : `Motivo da ação ${n}`}
      aria-invalid={invalido}
      maxLength={campo === "nota" ? 2000 : 200}
      value={a[campo] ?? ""}
      onChange={(e) => aoMudar({ ...a, [campo]: e.target.value })}
    />
  );
}

const separar = (texto: string) =>
  texto
    .split(",")
    .map((t) => t.trim())
    .filter((t) => t !== "");

function Mensagem({ n, acao: a, invalido, aoMudar }: Props) {
  return (
    <div className="space-y-2">
      <textarea
        aria-label={`Texto da ação ${n}`}
        aria-invalid={invalido && (a.texto ?? "").trim() === ""}
        className={`${CAMPO} h-20 py-2`}
        maxLength={2000}
        placeholder="Olá, {{primeiro_nome}}. Conseguiu ver o que enviamos?"
        value={a.texto ?? ""}
        onChange={(e) => aoMudar({ ...a, texto: e.target.value })}
      />
      <p className="text-xs text-muted-foreground">
        Use {"{{nome}}"} ou {"{{primeiro_nome}}"}. Passadas 24 h da última mensagem do cliente, a
        Meta só aceita template aprovado: aí sai o template de reserva.
      </p>
      <TemplateDeReserva n={n} acao={a} aoMudar={aoMudar} />
    </div>
  );
}

function TemplateDeReserva({ n, acao: a, aoMudar }: Omit<Props, "invalido">) {
  const templates = useTemplatesAprovados();
  const lista = templates.data ?? [];
  return (
    <>
      <Label htmlFor={`regra-acao-${n}-template`}>Template de reserva</Label>
      <Escolha
        id={`regra-acao-${n}-template`}
        valor={a.templateId ?? ""}
        vazio={templates.isPending ? "Lendo os templates" : "Escolha um template aprovado"}
        opcoes={lista.map((t) => [t.id, `${t.nome} (${t.idioma})`] as const)}
        aoMudar={(templateId) => aoMudar({ ...a, templateId })}
      />
      {templates.isSuccess && lista.length === 0 && (
        <p className="text-sm text-atencao">
          Nenhum template aprovado. Crie um em{" "}
          <a href="/templates" className="underline">
            Templates
          </a>
          .
        </p>
      )}
      {templates.isError && (
        <p className="text-sm text-destructive">Não foi possível ler os templates.</p>
      )}
    </>
  );
}

function Destino({ n, acao: a, aoMudar }: Props) {
  const destinos = useDestinos();
  const lista = destinos.data ?? [];
  return (
    <div className="space-y-1">
      <Escolha
        id={`regra-acao-${n}-destino`}
        rotulo={`Destino da ação ${n}`}
        valor={a.destinoId ?? ""}
        vazio={destinos.isPending ? "Lendo os destinos" : "Escolha o destino"}
        opcoes={lista.map((d) => [d.id, d.nome] as const)}
        aoMudar={(destinoId) => aoMudar({ ...a, destinoId })}
      />
      {destinos.isSuccess && lista.length === 0 && (
        <p className="text-sm text-atencao">
          Nenhum destino cadastrado. Cadastre em Conexões, Avisar outro sistema.
        </p>
      )}
      {destinos.isError && (
        <p className="text-sm text-destructive">Não foi possível ler os destinos.</p>
      )}
    </div>
  );
}
