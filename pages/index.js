import { useState, useMemo } from 'react';
import axios from 'axios';

const STEPS = {
    DATE: 1,
    SLOT_COURT: 2,
    CUSTOMER_INFO: 3,
    CHECKOUT: 4,
    CONFIRMATION: 5,
};

function ReservationFlow() {
    const [step, setStep] = useState(STEPS.DATE);
    const [selectedDate, setSelectedDate] = useState(null);
    const [availability, setAvailability] = useState([]); 
    const [reservationData, setReservationData] = useState({
        court_id: null,
        timeslot_id: null,
        reservation_date: null,
        customer_name: '',
        customer_phone: '',
        customer_email: '',
    });

    
    const handleDateSelect = async (date) => {
        setSelectedDate(date);
        setReservationData(prev => ({ ...prev, reservation_date: date }));
        
        const res = await axios.get(`http://localhost:8080/api/v1/availability?date=${date}`);
        setAvailability(res.data);
        setStep(STEPS.SLOT_COURT);
    };

    const handleCourtSelect = (timeslotId, courtId) => {
        setReservationData(prev => ({
            ...prev,
            timeslot_id: timeslotId,
            court_id: courtId,
        }));
        setStep(STEPS.CUSTOMER_INFO);
    };

    const handleCustomerSubmit = async () => {
        try {
            const finalData = { 
                ...reservationData, 
                reservation_date: selectedDate, 
            };

            const response = await axios.post('/api/v1/reservation', finalData);
            
            
            const reservationId = response.data.reservation_id;

            alert(`Reservasi sementara dibuat ID: ${reservationId}. Lanjut ke pembayaran.`);
            setStep(STEPS.CHECKOUT); 
        } catch (error) {
            alert("Gagal membuat reservasi: " + error.response.data);
        }
    };

    const renderStepContent = () => {
        switch (step) {
            case STEPS.DATE:
                return (
                    <div className="card-sporty">
                        <h2 className="text-2xl font-bold mb-6 text-gray-800">1. Pilih Tanggal Reservasi</h2>
                        <input 
                            type="date"
                            onChange={(e) => handleDateSelect(e.target.value)}
                            className="input-field"
                        />
                    </div>
                );

            case STEPS.SLOT_COURT:
                return (
                    <div className="card-sporty">
                        <h2 className="text-2xl font-bold">2. Pilih Slot & Lapangan</h2>
                        <p>Total Slot Tersedia: {availability?.length || 0}</p>
                    </div>
                );
            
      
            
            default:
                return (
                    <div className="text-center p-6 text-gray-500">
                        <p>Memuat...</p>
                    </div>
                );
        }
    };
    return (
        <div className="min-h-screen bg-gray-100 p-8">
            <h1 className="text-4xl font-extrabold text-center mb-10 text-gray-900">
                Aplikasi Reservasi Bulutangkis DIRO
            </h1>
            <div className="max-w-4xl mx-auto">
        
                {renderStepContent()} 
            </div>
        </div>
    );
 
}

export default ReservationFlow;