'use client';

import type { SVGProps } from 'react';

interface IconProps extends SVGProps<SVGSVGElement> {
  className?: string;
}

export function InfraViewLogo({ className = 'h-7 w-7' }: IconProps) {
  return (
    <svg viewBox="0 0 32 32" fill="none" className={className} aria-hidden="true">
      <rect width="32" height="32" rx="8" fill="#162032" stroke="#283852" strokeWidth="1.5" />
      <path
        d="M9.5 19.5a4 4 0 0 1 .4-7.98A5.5 5.5 0 0 1 20.6 10a4.5 4.5 0 0 1 1.9 8.58"
        stroke="#FF9900"
        strokeWidth="2"
        strokeLinecap="round"
      />
      <circle cx="11" cy="21" r="2" fill="#38BDF8" />
      <circle cx="16" cy="23.5" r="2" fill="#FF9900" />
      <circle cx="21" cy="21" r="2" fill="#38BDF8" />
      <path d="M12.7 21.8 14.3 22.7M17.7 22.7l1.6-.9" stroke="#64748B" strokeWidth="1.4" />
    </svg>
  );
}

export interface ServiceVisual {
  label: string;
  accentHex: string;
  badgeBg: string;
  borderLeft: string;
  icon: (props: IconProps) => React.ReactNode;
}

export function getServiceVisual(service: string, resourceType?: string): ServiceVisual {
  if (resourceType === 'aws_security_group') {
    return {
      label: 'Security Group',
      accentHex: '#F43F5E',
      badgeBg: 'bg-rose-500/12 text-rose-400 ring-1 ring-rose-500/25',
      borderLeft: 'border-l-rose-500',
      icon: (props) => (
        <svg viewBox="0 0 24 24" fill="none" {...props}>
          <path
            d="M12 3 4.5 6.2v5.3c0 4.6 3.2 8.7 7.5 9.8 4.3-1.1 7.5-5.2 7.5-9.8V6.2L12 3Z"
            fill="#F43F5E"
            fillOpacity="0.18"
            stroke="#FB7185"
            strokeWidth="1.6"
            strokeLinejoin="round"
          />
          <path d="M9.5 12.2 11.2 14l3.5-3.8" stroke="#FDA4AF" strokeWidth="1.7" strokeLinecap="round" strokeLinejoin="round" />
        </svg>
      ),
    };
  }

  if (resourceType === 'aws_subnet') {
    return {
      label: 'Subnet',
      accentHex: '#38BDF8',
      badgeBg: 'bg-sky-500/12 text-sky-400 ring-1 ring-sky-500/25',
      borderLeft: 'border-l-sky-400',
      icon: (props) => (
        <svg viewBox="0 0 24 24" fill="none" {...props}>
          <rect x="3.5" y="4.5" width="17" height="15" rx="3" fill="#38BDF8" fillOpacity="0.15" stroke="#38BDF8" strokeWidth="1.5" strokeDasharray="3 2" />
          <rect x="7" y="8" width="4" height="8" rx="1" fill="#38BDF8" fillOpacity="0.7" />
          <rect x="13" y="8" width="4" height="8" rx="1" fill="#7DD3FC" fillOpacity="0.7" />
        </svg>
      ),
    };
  }

  switch (service) {
    case 'ec2':
      return {
        label: 'EC2',
        accentHex: '#FF9900',
        badgeBg: 'bg-[#FF9900]/15 text-[#FFB84D] ring-1 ring-[#FF9900]/30',
        borderLeft: 'border-l-[#FF9900]',
        icon: (props) => (
          <svg viewBox="0 0 24 24" fill="none" {...props}>
            <rect x="6" y="6" width="12" height="12" rx="2" fill="#FF9900" fillOpacity="0.2" stroke="#FF9900" strokeWidth="1.6" />
            <rect x="9.5" y="9.5" width="5" height="5" rx="0.8" fill="#FFB84D" />
            <path d="M9 3v3M15 3v3M9 18v3M15 18v3M3 9h3M3 15h3M18 9h3M18 15h3" stroke="#FF9900" strokeWidth="1.5" strokeLinecap="round" />
          </svg>
        ),
      };
    case 'lambda':
      return {
        label: 'Lambda',
        accentHex: '#F97316',
        badgeBg: 'bg-orange-500/15 text-orange-300 ring-1 ring-orange-500/30',
        borderLeft: 'border-l-orange-500',
        icon: (props) => (
          <svg viewBox="0 0 24 24" fill="none" {...props}>
            <rect x="3.5" y="3.5" width="17" height="17" rx="3.5" fill="#F97316" fillOpacity="0.16" stroke="#FB923C" strokeWidth="1.5" />
            <path d="M8.5 17.5 11.8 10l-1.6-3.5H8.5M12 10l3.5 7.5" stroke="#FDBA74" strokeWidth="1.8" strokeLinecap="round" strokeLinejoin="round" />
          </svg>
        ),
      };
    case 'vpc':
      return {
        label: 'VPC',
        accentHex: '#38BDF8',
        badgeBg: 'bg-sky-500/15 text-sky-300 ring-1 ring-sky-500/30',
        borderLeft: 'border-l-sky-500',
        icon: (props) => (
          <svg viewBox="0 0 24 24" fill="none" {...props}>
            <path
              d="M7 18h10.2a3.3 3.3 0 0 0 .4-6.58A4.8 4.8 0 0 0 8.2 9.8a3.8 3.8 0 0 0-1.2 8.2Z"
              fill="#38BDF8"
              fillOpacity="0.18"
              stroke="#38BDF8"
              strokeWidth="1.6"
              strokeLinejoin="round"
            />
            <circle cx="10" cy="14" r="1.2" fill="#7DD3FC" />
            <circle cx="14.5" cy="14" r="1.2" fill="#7DD3FC" />
            <path d="M11.2 14h2.1" stroke="#7DD3FC" strokeWidth="1.3" />
          </svg>
        ),
      };
    case 'rds':
      return {
        label: 'RDS',
        accentHex: '#6366F1',
        badgeBg: 'bg-indigo-500/15 text-indigo-300 ring-1 ring-indigo-500/30',
        borderLeft: 'border-l-indigo-500',
        icon: (props) => (
          <svg viewBox="0 0 24 24" fill="none" {...props}>
            <ellipse cx="12" cy="6.5" rx="7" ry="2.8" fill="#6366F1" fillOpacity="0.25" stroke="#818CF8" strokeWidth="1.6" />
            <path d="M5 6.5v11c0 1.55 3.13 2.8 7 2.8s7-1.25 7-2.8v-11" stroke="#818CF8" strokeWidth="1.6" />
            <path d="M5 12c0 1.55 3.13 2.8 7 2.8s7-1.25 7-2.8" stroke="#818CF8" strokeWidth="1.4" />
          </svg>
        ),
      };
    case 's3':
      return {
        label: 'S3',
        accentHex: '#10B981',
        badgeBg: 'bg-emerald-500/15 text-emerald-300 ring-1 ring-emerald-500/30',
        borderLeft: 'border-l-emerald-500',
        icon: (props) => (
          <svg viewBox="0 0 24 24" fill="none" {...props}>
            <path d="M5.5 6.5h13l-1.5 11.8a1.5 1.5 0 0 1-1.5 1.2H8.5a1.5 1.5 0 0 1-1.5-1.2L5.5 6.5Z" fill="#10B981" fillOpacity="0.2" stroke="#34D399" strokeWidth="1.6" />
            <ellipse cx="12" cy="6.5" rx="6.5" ry="2" fill="#065F46" stroke="#34D399" strokeWidth="1.6" />
          </svg>
        ),
      };
    case 'elb':
      return {
        label: 'ELB',
        accentHex: '#A78BFA',
        badgeBg: 'bg-violet-500/15 text-violet-300 ring-1 ring-violet-500/30',
        borderLeft: 'border-l-violet-500',
        icon: (props) => (
          <svg viewBox="0 0 24 24" fill="none" {...props}>
            <circle cx="5.5" cy="12" r="2.2" fill="#A78BFA" />
            <circle cx="18.5" cy="6.5" r="2" stroke="#C4B5FD" strokeWidth="1.6" />
            <circle cx="18.5" cy="12" r="2" stroke="#C4B5FD" strokeWidth="1.6" />
            <circle cx="18.5" cy="17.5" r="2" stroke="#C4B5FD" strokeWidth="1.6" />
            <path d="M7.7 12H12m0 0 4.5-5.5M12 12h4.5M12 12l4.5 5.5" stroke="#A78BFA" strokeWidth="1.5" strokeLinecap="round" />
          </svg>
        ),
      };
    case 'iam':
      return {
        label: 'IAM',
        accentHex: '#FB7185',
        badgeBg: 'bg-rose-500/15 text-rose-300 ring-1 ring-rose-500/30',
        borderLeft: 'border-l-rose-500',
        icon: (props) => (
          <svg viewBox="0 0 24 24" fill="none" {...props}>
            <circle cx="9" cy="12" r="3.8" fill="#F43F5E" fillOpacity="0.2" stroke="#FB7185" strokeWidth="1.6" />
            <circle cx="9" cy="12" r="1.2" fill="#FDA4AF" />
            <path d="M12.8 12H20v2.5M17 12v2" stroke="#FB7185" strokeWidth="1.7" strokeLinecap="round" strokeLinejoin="round" />
          </svg>
        ),
      };
    default:
      return {
        label: service.toUpperCase(),
        accentHex: '#94A3B8',
        badgeBg: 'bg-slate-500/15 text-slate-300 ring-1 ring-slate-500/30',
        borderLeft: 'border-l-slate-500',
        icon: (props) => (
          <svg viewBox="0 0 24 24" fill="none" {...props}>
            <rect x="4" y="4" width="16" height="16" rx="3" fill="#64748B" fillOpacity="0.2" stroke="#94A3B8" strokeWidth="1.6" />
          </svg>
        ),
      };
  }
}
