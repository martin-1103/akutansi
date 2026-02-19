import { Link } from "react-router-dom";
import { TrendingUp, Scale, Banknote, ClipboardCheck } from "lucide-react";

const reportCards = [
  {
    href: "/reports/laba-rugi",
    icon: TrendingUp,
    title: "Laporan Laba Rugi",
    description: "Pendapatan dan beban perusahaan selama suatu periode",
  },
  {
    href: "/reports/neraca",
    icon: Scale,
    title: "Neraca",
    description: "Posisi keuangan perusahaan pada tanggal tertentu",
  },
  {
    href: "/reports/arus-kas",
    icon: Banknote,
    title: "Laporan Arus Kas",
    description: "Arus masuk dan keluar kas selama suatu periode",
    disabled: true,
  },
  {
    href: "/reports/trial-balance",
    icon: ClipboardCheck,
    title: "Neraca Saldo",
    description: "Saldo debit dan kredit seluruh akun",
    disabled: true,
  },
];

export default function ReportsPage() {
  return (
    <div className="space-y-4">
      <div>
        <h1 className="text-2xl font-semibold text-gray-900">
          Laporan Keuangan
        </h1>
        <p className="text-sm text-gray-500 mt-0.5">
          Pilih jenis laporan yang ingin dilihat
        </p>
      </div>

      <div className="grid gap-4 sm:grid-cols-2">
        {reportCards.map((card) => {
          const Icon = card.icon;
          const content = (
            <div
              className={`border rounded-lg bg-white p-6 space-y-2 ${
                card.disabled
                  ? "opacity-50 cursor-not-allowed"
                  : "hover:border-gray-400 hover:shadow-sm transition-all cursor-pointer"
              }`}
            >
              <div className="flex items-center gap-3">
                <div className="flex h-10 w-10 items-center justify-center rounded-lg bg-gray-100">
                  <Icon className="h-5 w-5 text-gray-700" />
                </div>
                <h2 className="text-base font-medium text-gray-900">
                  {card.title}
                </h2>
              </div>
              <p className="text-sm text-gray-500">{card.description}</p>
              {card.disabled && (
                <span className="inline-block text-xs text-gray-400 bg-gray-50 px-2 py-0.5 rounded">
                  Segera hadir
                </span>
              )}
            </div>
          );

          if (card.disabled) {
            return <div key={card.href}>{content}</div>;
          }

          return (
            <Link key={card.href} to={card.href}>
              {content}
            </Link>
          );
        })}
      </div>
    </div>
  );
}
