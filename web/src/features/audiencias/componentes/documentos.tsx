import { Button } from "@/ui/button";

import { SeloFaseDois } from "./fase-dois";

// spec 033, cenário 27: gerar o rol depende da Produção Jurídica (spec 034) e a tarefa do módulo
// Tarefas; até lá os botões ficam iguais ao NM ONE, desligados e com o motivo
const BOTOES = [
  {
    rotulo: "Gerar Rol de Testemunhas",
    motivo: "Depende da Produção Jurídica (spec 034), ainda não disponível",
    variante: "padrao",
  },
  {
    rotulo: "Criar tarefa para protocolo",
    motivo: "Depende do módulo Tarefas, ainda não disponível",
    variante: "contorno",
  },
] as const;

export function Documentos() {
  return (
    <div className="space-y-4">
      <div className="flex flex-wrap gap-2">
        {BOTOES.map((b) => (
          <Button
            key={b.rotulo}
            variante={b.variante}
            className="h-8 px-3"
            disabled
            title={b.motivo}
          >
            {b.rotulo}
          </Button>
        ))}
        <Button
          variante="contorno"
          className="h-8 px-3"
          disabled
          title="Fase 2 — integração com assinatura eletrônica ainda não disponível"
        >
          Enviar para assinatura <SeloFaseDois />
        </Button>
      </div>
      <p className="text-xs text-muted-foreground">
        Gerar o rol e criar a tarefa ficam desligados até a Produção Jurídica e o módulo Tarefas
        chegarem ao sistema.
      </p>
      <div className="flex flex-col items-center gap-2 rounded-lg border border-dashed px-6 py-12 text-center">
        <p className="font-medium">Nenhum documento vinculado a esta audiência</p>
        <p className="max-w-sm text-sm text-muted-foreground">
          Rol de testemunhas, petições e outros documentos gerados para esta audiência aparecem aqui
          e também na Produção Jurídica.
        </p>
      </div>
    </div>
  );
}
