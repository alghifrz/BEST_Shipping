import { Navigate, Route, Routes } from "react-router-dom";
import { AdminAccountsPage } from "./pages/AdminAccountsPage";
import { AdminDailyChecklistPage } from "./pages/AdminDailyChecklistPage";
import { AdminDashboardPage } from "./pages/AdminDashboardPage";
import { AdminPMSPage } from "./pages/AdminPMSPage";
import { AdminPMSTrackingPage } from "./pages/AdminPMSTrackingPage";
import { AdminPMSTasksPage } from "./pages/AdminPMSTasksPage";
import { AdminPMSVesselPage } from "./pages/AdminPMSVesselPage";
import { AdminReportsPage } from "./pages/AdminReportsPage";
import { DailyReportFormPage } from "./pages/DailyReportFormPage";
import { DailyReportMinePage } from "./pages/DailyReportMinePage";
import { HomePage } from "./pages/HomePage";
import { MasukPage } from "./pages/MasukPage";
import { PMSChecklistPage } from "./pages/PMSChecklistPage";
import { PMSDeckCategoryPage } from "./pages/PMSDeckCategoryPage";
import { PMSDeckPage } from "./pages/PMSDeckPage";
import { PMSEngineEquipmentPage } from "./pages/PMSEngineEquipmentPage";
import { PMSEnginePage } from "./pages/PMSEnginePage";
import { PMSMinePage } from "./pages/PMSMinePage";
import { ReportDetailPage } from "./pages/ReportDetailPage";

export function App() {
  return (
    <Routes>
      <Route path="/masuk" element={<MasukPage />} />
      <Route path="/" element={<HomePage />} />
      <Route path="/laporan" element={<DailyReportFormPage />} />
      <Route path="/laporan/:id" element={<ReportDetailPage />} />
      <Route path="/riwayat" element={<DailyReportMinePage />} />
      <Route path="/pms" element={<PMSMinePage />} />
      <Route path="/pms/engine" element={<PMSEnginePage />} />
      <Route path="/pms/engine/:equipmentID" element={<PMSEngineEquipmentPage />} />
      <Route path="/pms/deck" element={<PMSDeckPage />} />
      <Route path="/pms/deck/:categoryID" element={<PMSDeckCategoryPage />} />
      <Route path="/pms/:id" element={<PMSChecklistPage />} />
      <Route path="/admin" element={<AdminDashboardPage />} />
      <Route path="/admin/laporan" element={<AdminReportsPage />} />
      <Route path="/admin/laporan/:id" element={<ReportDetailPage />} />
      <Route path="/admin/form-harian" element={<AdminDailyChecklistPage />} />
      <Route path="/admin/form-pms" element={<AdminPMSTasksPage />} />
      <Route path="/admin/pms-kapal" element={<AdminPMSVesselPage />} />
      <Route path="/admin/pms" element={<AdminPMSPage />} />
      <Route path="/admin/pms/pelacakan" element={<AdminPMSTrackingPage />} />
      <Route path="/admin/pms/:id" element={<PMSChecklistPage />} />
      <Route path="/admin/akun" element={<AdminAccountsPage />} />
      <Route path="*" element={<Navigate to="/masuk" replace />} />
    </Routes>
  );
}
