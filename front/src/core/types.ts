export type UUID = string;

export interface BaseModel {
  id: UUID;
  created_at: string;
  updated_at: string;
  deleted_at?: string;
}

export interface Department extends BaseModel {
  name: string;
  code: string;
  building?: string;
  address?: string;
  head_phone?: string;
}

export interface Person extends BaseModel {
  last_name: string;
  first_name: string;
  middle_name?: string;
  birth_date?: string;
  phone?: string;
  email?: string;
}

export interface Employee extends BaseModel {
  person_uuid: UUID;
  person?: Person;
  department_uuid: UUID;
  department?: Department;
  position: string;
  qualification_cert?: string;
  hire_date: string;
  status: 'active' | 'on_leave' | 'dismissed';
}

export type RiskClass = '1' | '2a' | '2b' | '3';

export interface DeviceType extends BaseModel {
  name: string;
  gosreestr_number: string;
  risk_class: RiskClass;
  verification_interval_months: number;
  maintenance_interval_months: number;
  measurable_units?: string[];
  description?: string;
}

export interface MedicalDevice extends BaseModel {
  serial_number: string;
  inventory_number: string;
  device_type_uuid: UUID;
  device_type?: DeviceType;
  manufacturer: string;
  model_name: string;
  reg_certificate: string;
  measurement_range: string;
  accuracy_class: number;
  purchase_date: string;
  cost: number;
  lifespan_years: number;
}

export type LifecycleStatus =
  | 'in_use'
  | 'on_verification'
  | 'in_maintenance'
  | 'in_repair'
  | 'quarantine'
  | 'decommissioned';

export interface DeviceStatus extends BaseModel {
  medical_device_uuid: UUID;
  medical_device?: MedicalDevice;
  status: LifecycleStatus;
  department_uuid: UUID;
  department?: Department;
  room_number?: string;
  responsible_employee_uuid?: UUID | null;
  responsible_employee?: Employee;
}

export interface VerificationHistory extends BaseModel {
  medical_device_uuid: UUID;
  medical_device?: MedicalDevice;
  verification_date: string;
  verification_type: 'primary' | 'periodic' | 'extraordinary';
  result: 'passed' | 'failed';
  certificate_number?: string;
  verifying_organization: string;
  verified_by_employee_uuid: UUID;
  verified_by_employee?: Employee;
  notes?: string;
}

export interface MaintenanceLog extends BaseModel {
  medical_device_uuid: UUID;
  medical_device?: MedicalDevice;
  performed_date: string;
  maintenance_type: 'commissioning' | 'scheduled_to' | 'calibration' | 'repair' | 'software_update';
  performed_by_employee_uuid: UUID;
  performed_by_employee?: Employee;
  service_organization?: string;
  work_description: string;
  cost: number;
  result: 'completed' | 'requires_parts' | 'unrepairable';
}

export interface OperationLog extends BaseModel {
  medical_device_uuid: UUID;
  medical_device?: MedicalDevice;
  operation_date: string;
  operating_hours: number;
  operator_employee_uuid?: UUID | null;
  operator_employee?: Employee;
  notes?: string;
}

export interface VerificationDueReport {
  device_id: UUID;
  serial_number: string;
  inventory_number: string;
  model_name: string;
  device_type_name: string;
  gosreestr_number: string;
  risk_class: RiskClass;
  department_name: string;
  last_verification: string;
  next_verification: string;
  days_remaining: number;
  status: 'overdue' | 'due_soon' | 'ok';
  verifying_organization: string;
  responsible_person: string;
}

export interface DepreciationReport {
  device_id: UUID;
  serial_number: string;
  inventory_number: string;
  manufacturer: string;
  model_name: string;
  device_type_name: string;
  department_name: string;
  purchase_date: string;
  original_cost: number;
  lifespan_years: number;
  years_in_service: number;
  annual_depreciation: number;
  monthly_depreciation: number;
  accumulated_depr: number;
  residual_value: number;
  depreciation_percent: number;
}

export interface MaintenanceReport {
  device_id: UUID;
  serial_number: string;
  inventory_number: string;
  model_name: string;
  device_type_name: string;
  department_name: string;
  maintenance_interval_months: number;
  total_works: number;
  repairs_count: number;
  total_cost: number;
  last_maintenance_date: string | null;
  next_maintenance_date: string;
  days_remaining: number;
  maintenance_status: 'overdue' | 'due_soon' | 'ok';
}

export interface EmployeeReport {
  employee_id: UUID;
  full_name: string;
  position: string;
  department_name: string;
  qualification_cert: string;
  assigned_devices_count: number;
  assigned_devices: string;
  verifications_count: number;
  maintenance_count: number;
  last_activity_date: string | null;
}

export interface DepartmentReport {
  department_id: UUID;
  department_name: string;
  department_code: string;
  building: string;
  device_count: number;
  employee_count: number;
  total_device_value: number;
  total_maintenance_cost: number;
  devices_by_status: Record<string, number>;
  overdue_verifications: number;
  upcoming_verifications: number;
  devices_list: string;
}

export interface OperatingTimeReport {
  device_id: UUID;
  inventory_number: string;
  serial_number: string;
  model_name: string;
  device_type_name: string;
  department_name: string;
  sessions_count: number;
  total_hours: number;
  first_record_date: string | null;
  last_record_date: string | null;
}

export interface DeviceGroupReport {
  type_id: UUID;
  type_name: string;
  gosreestr_number: string;
  risk_class: RiskClass;
  verification_interval_months: number;
  device_count: number;
  total_value: number;
  devices_list: string;
}

export interface SpecificationReport {
  device_id: UUID;
  inventory_number: string;
  serial_number: string;
  device_type_name: string;
  gosreestr_number: string;
  risk_class: RiskClass;
  manufacturer: string;
  model_name: string;
  reg_certificate: string;
  measurement_range: string;
  accuracy_class: number;
  measurable_units: string;
  department_name: string;
}

export interface InVerificationReport {
  device_id: UUID;
  inventory_number: string;
  serial_number: string;
  model_name: string;
  device_type_name: string;
  gosreestr_number: string;
  department_name: string;
  room_number: string;
  responsible_person: string;
  last_verification_date: string | null;
}

export interface DeviceSummaryReport {
  total_count: number;
  total_value: number;
  total_residual_value: number;
  annual_maintenance_cost: number;
  total_operating_hours: number;
  by_status: Record<string, number>;
  by_risk_class: Record<string, number>;
  by_department: {
    department_id: UUID;
    department_name: string;
    device_count: number;
    total_value: number;
    residual_value: number;
  }[];
  by_type: {
    type_id: UUID;
    type_name: string;
    gosreestr_number: string;
    risk_class: RiskClass;
    device_count: number;
    total_value: number;
  }[];
  verification_stats: {
    overdue_count: number;
    due_this_month: number;
    due_next_month: number;
    verified_count: number;
    pass_rate_percent: number;
  };
  maintenance_stats: {
    total_logs_this_year: number;
    repairs_this_year: number;
    scheduled_to_overdue: number;
  };
}
