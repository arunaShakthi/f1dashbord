"""
Data models for F1 data extraction that align with the database schema.
These models represent the raw extracted data from FastF1 before transformation.
"""

from dataclasses import dataclass, asdict
from typing import List, Optional, Dict, Any
from datetime import datetime
import pandas as pd


@dataclass
class WeatherData:
    """Weather conditions for a race session"""
    temperature: float
    humidity: float
    wind_speed: float
    condition: str  # sunny, cloudy, rainy, night
    
    @classmethod
    def from_fastf1_weather(cls, weather_df: pd.DataFrame) -> 'WeatherData':
        """Create WeatherData from FastF1 weather DataFrame"""
        if weather_df.empty:
            return cls(temperature=25.0, humidity=60.0, wind_speed=5.0, condition="sunny")
        
        # Get the latest weather data
        latest = weather_df.iloc[-1]
        return cls(
            temperature=float(latest.get('AirTemp', 25.0)),
            humidity=float(latest.get('Humidity', 60.0)),
            wind_speed=float(latest.get('WindSpeed', 5.0)),
            condition=cls._map_weather_condition(latest)
        )
    
    @staticmethod
    def _map_weather_condition(weather_row: pd.Series) -> str:
        """Map FastF1 weather data to our condition categories"""
        # This is a simplified mapping - could be enhanced with more sophisticated logic
        if pd.isna(weather_row.get('AirTemp')):
            return "sunny"
        
        temp = weather_row.get('AirTemp', 25.0)
        if temp < 15:
            return "night"
        elif temp > 30:
            return "sunny"
        else:
            return "cloudy"


@dataclass
class RaceData:
    """Race event data extracted from FastF1"""
    id: int
    name: str
    track: str
    country: str
    country_code: str
    date: datetime
    session_type: str
    weather: WeatherData
    status: str  # completed, ongoing, upcoming
    
    @classmethod
    def from_fastf1_session(cls, session, race_id: int) -> 'RaceData':
        """Create RaceData from FastF1 session object"""
        event = session.event
        weather = WeatherData.from_fastf1_weather(session.weather_data)
        
        return cls(
            id=race_id,
            name=event.get('EventName', 'Unknown Race'),
            track=event.get('Location', 'Unknown Track'),
            country=event.get('Country', 'Unknown'),
            country_code=event.get('Country', 'XX')[:2].upper(),
            date=session.date if session.date else datetime.now(),
            session_type=session.name,
            weather=weather,
            status="completed" if session.results is not None else "upcoming"
        )


@dataclass
class DriverData:
    """Driver data extracted from FastF1"""
    id: int
    name: str
    abbreviation: str
    team: str
    number: int
    nationality: str
    position: Optional[int] = None
    points: int = 0
    time: Optional[str] = None
    status: str = "Unknown"
    
    @classmethod
    def from_fastf1_result(cls, result: pd.Series, driver_id: int) -> 'DriverData':
        """Create DriverData from FastF1 result Series"""
        return cls(
            id=driver_id,
            name=result.get('FullName', 'Unknown Driver'),
            abbreviation=result.get('Abbreviation', 'UNK'),
            team=result.get('TeamName', 'Unknown Team'),
            number=int(result.get('DriverNumber', 0)),
            nationality=result.get('CountryCode', 'Unknown'),
            position=int(result.get('Position')) if pd.notna(result.get('Position')) else None,
            points=0,  # Would need championship data
            time=str(result.get('Time')) if pd.notna(result.get('Time')) else None,
            status=result.get('Status', 'Unknown')
        )


@dataclass
class ConstructorData:
    """Constructor/team data extracted from FastF1"""
    id: int
    name: str
    position: int
    points: int = 0
    drivers: List[DriverData] = None
    color: str = "#000000"
    logo: str = ""
    
    def __post_init__(self):
        if self.drivers is None:
            self.drivers = []


@dataclass
class LapTimeData:
    """Lap time data extracted from FastF1"""
    race_id: int
    driver_id: int
    driver_name: str
    lap_number: int
    time: float  # in seconds
    sector1: Optional[float] = None
    sector2: Optional[float] = None
    sector3: Optional[float] = None
    position: Optional[int] = None
    is_personal_best: bool = False
    compound: Optional[str] = None
    
    @classmethod
    def from_fastf1_lap(cls, lap: pd.Series, race_id: int, driver_id: int, driver_name: str) -> 'LapTimeData':
        """Create LapTimeData from FastF1 lap Series"""
        return cls(
            race_id=race_id,
            driver_id=driver_id,
            driver_name=driver_name,
            lap_number=int(lap.get('LapNumber', 0)),
            time=lap.get('LapTime').total_seconds() if pd.notna(lap.get('LapTime')) else 0.0,
            sector1=lap.get('Sector1Time').total_seconds() if pd.notna(lap.get('Sector1Time')) else None,
            sector2=lap.get('Sector2Time').total_seconds() if pd.notna(lap.get('Sector2Time')) else None,
            sector3=lap.get('Sector3Time').total_seconds() if pd.notna(lap.get('Sector3Time')) else None,
            position=int(lap.get('Position')) if pd.notna(lap.get('Position')) else None,
            is_personal_best=lap.get('IsPersonalBest', False),
            compound=lap.get('Compound') if pd.notna(lap.get('Compound')) else None
        )


@dataclass
class TelemetryData:
    """Telemetry data extracted from FastF1"""
    race_id: int
    driver_id: int
    driver_name: str
    distance: float  # in meters
    speed: float  # in km/h
    throttle: float  # percentage 0-100
    brake: float  # percentage 0-100
    gear: int  # 1-8
    rpm: int
    timestamp: datetime
    
    @classmethod
    def from_fastf1_telemetry(cls, telemetry_row: pd.Series, race_id: int, driver_id: int, driver_name: str) -> 'TelemetryData':
        """Create TelemetryData from FastF1 telemetry Series"""
        return cls(
            race_id=race_id,
            driver_id=driver_id,
            driver_name=driver_name,
            distance=float(telemetry_row.get('Distance', 0.0)),
            speed=float(telemetry_row.get('Speed', 0.0)),
            throttle=float(telemetry_row.get('Throttle', 0.0)),
            brake=float(telemetry_row.get('Brake', 0.0)),
            gear=int(telemetry_row.get('nGear', 0)) if pd.notna(telemetry_row.get('nGear')) else 0,
            rpm=int(telemetry_row.get('RPM', 0)) if pd.notna(telemetry_row.get('RPM')) else 0,
            timestamp=telemetry_row.get('Time', datetime.now())
        )


@dataclass
class SeasonData:
    """Complete season data including all races and standings"""
    year: int
    races: List[RaceData]
    drivers: List[DriverData]
    constructors: List[ConstructorData]
    
    def __post_init__(self):
        if self.races is None:
            self.races = []
        if self.drivers is None:
            self.drivers = []
        if self.constructors is None:
            self.constructors = []


def to_dict(obj) -> Dict[str, Any]:
    """Convert dataclass to dictionary for JSON serialization"""
    if hasattr(obj, '__dataclass_fields__'):
        return asdict(obj)
    elif isinstance(obj, list):
        return [to_dict(item) for item in obj]
    else:
        return obj
