"""
Data Transformation Module

This module handles the transformation of FastF1 data into formats compatible
with the application database schema. It includes data normalization, cleaning,
and validation procedures.
"""

import logging
from typing import List, Dict, Any, Optional, Tuple
from datetime import datetime
import re
import json

from models import (
    RaceData, DriverData, ConstructorData, LapTimeData, 
    TelemetryData, WeatherData, to_dict
)

logger = logging.getLogger(__name__)


class DataTransformer:
    """Handles transformation of FastF1 data to database-compatible format"""
    
    def __init__(self):
        self.team_mapping = self._load_team_mapping()
        self.driver_mapping = self._load_driver_mapping()
        self.country_mapping = self._load_country_mapping()
    
    def _load_team_mapping(self) -> Dict[str, Dict[str, Any]]:
        """Load team mapping for constructor data"""
        return {
            "Red Bull Racing": {
                "color": "#3671C6",
                "logo": "https://example.com/logos/redbull.png",
                "full_name": "Oracle Red Bull Racing"
            },
            "Mercedes": {
                "color": "#00D2BE",
                "logo": "https://example.com/logos/mercedes.png",
                "full_name": "Mercedes-AMG Petronas F1 Team"
            },
            "Ferrari": {
                "color": "#DC143C",
                "logo": "https://example.com/logos/ferrari.png",
                "full_name": "Scuderia Ferrari"
            },
            "McLaren": {
                "color": "#FF8700",
                "logo": "https://example.com/logos/mclaren.png",
                "full_name": "McLaren F1 Team"
            },
            "Aston Martin": {
                "color": "#006F62",
                "logo": "https://example.com/logos/astonmartin.png",
                "full_name": "Aston Martin Aramco Cognizant F1 Team"
            },
            "Alpine": {
                "color": "#0090FF",
                "logo": "https://example.com/logos/alpine.png",
                "full_name": "BWT Alpine F1 Team"
            },
            "Williams": {
                "color": "#005AFF",
                "logo": "https://example.com/logos/williams.png",
                "full_name": "Williams Racing"
            },
            "AlphaTauri": {
                "color": "#2B4562",
                "logo": "https://example.com/logos/alphatauri.png",
                "full_name": "Scuderia AlphaTauri"
            },
            "Alfa Romeo": {
                "color": "#900000",
                "logo": "https://example.com/logos/alfaromeo.png",
                "full_name": "Alfa Romeo F1 Team Stake"
            },
            "Haas": {
                "color": "#FFFFFF",
                "logo": "https://example.com/logos/haas.png",
                "full_name": "MoneyGram Haas F1 Team"
            }
        }
    
    def _load_driver_mapping(self) -> Dict[str, Dict[str, Any]]:
        """Load driver mapping for additional data"""
        return {
            "VER": {"full_name": "Max Verstappen", "nationality": "NED"},
            "HAM": {"full_name": "Lewis Hamilton", "nationality": "GBR"},
            "LEC": {"full_name": "Charles Leclerc", "nationality": "MON"},
            "SAI": {"full_name": "Carlos Sainz", "nationality": "ESP"},
            "NOR": {"full_name": "Lando Norris", "nationality": "GBR"},
            "PIA": {"full_name": "Oscar Piastri", "nationality": "AUS"},
            "ALO": {"full_name": "Fernando Alonso", "nationality": "ESP"},
            "STR": {"full_name": "Lance Stroll", "nationality": "CAN"},
            "OCO": {"full_name": "Esteban Ocon", "nationality": "FRA"},
            "GAS": {"full_name": "Pierre Gasly", "nationality": "FRA"},
            "RUS": {"full_name": "George Russell", "nationality": "GBR"},
            "BOT": {"full_name": "Valtteri Bottas", "nationality": "FIN"},
            "ALB": {"full_name": "Alexander Albon", "nationality": "THA"},
            "TSU": {"full_name": "Yuki Tsunoda", "nationality": "JPN"},
            "ZHO": {"full_name": "Zhou Guanyu", "nationality": "CHN"},
            "MAG": {"full_name": "Kevin Magnussen", "nationality": "DEN"},
            "HUL": {"full_name": "Nico Hulkenberg", "nationality": "GER"}
        }
    
    def _load_country_mapping(self) -> Dict[str, str]:
        """Load country code mapping"""
        return {
            "Monaco": "MCO",
            "United Kingdom": "GBR",
            "Italy": "ITA",
            "Spain": "ESP",
            "France": "FRA",
            "Germany": "DEU",
            "Austria": "AUT",
            "Hungary": "HUN",
            "Belgium": "BEL",
            "Netherlands": "NLD",
            "Canada": "CAN",
            "United States": "USA",
            "Brazil": "BRA",
            "Japan": "JPN",
            "Australia": "AUS",
            "Singapore": "SGP",
            "Mexico": "MEX",
            "Qatar": "QAT",
            "Saudi Arabia": "SAU",
            "UAE": "ARE"
        }
    
    def transform_race_data(self, race_data: RaceData) -> Dict[str, Any]:
        """Transform race data to database format"""
        try:
            # Clean and validate race data
            cleaned_name = self._clean_text(race_data.name)
            cleaned_track = self._clean_text(race_data.track)
            cleaned_country = self._clean_text(race_data.country)
            
            # Get proper country code
            country_code = self.country_mapping.get(race_data.country, race_data.country_code)
            
            # Validate session type
            valid_session_types = ["Practice", "Qualifying", "Race", "Sprint"]
            session_type = race_data.session_type if race_data.session_type in valid_session_types else "Race"
            
            # Transform weather data
            weather_data = self._transform_weather_data(race_data.weather)
            
            return {
                "id": race_data.id,
                "name": cleaned_name,
                "track": cleaned_track,
                "country": cleaned_country,
                "country_code": country_code,
                "date": race_data.date,
                "session_type": session_type,
                "weather": weather_data,
                "created_at": datetime.now(),
                "updated_at": datetime.now()
            }
        except Exception as e:
            logger.error(f"Failed to transform race data: {e}")
            raise
    
    def transform_driver_data(self, driver_data: DriverData, race_id: int) -> Dict[str, Any]:
        """Transform driver data to database format"""
        try:
            # Clean and validate driver data
            cleaned_name = self._clean_text(driver_data.name)
            cleaned_nationality = self._clean_text(driver_data.nationality)
            
            # Get team ID (would need to be resolved from constructor table)
            team_id = self._resolve_team_id(driver_data.team)
            
            # Validate driver number
            driver_number = max(1, min(99, driver_data.number)) if driver_data.number else 1
            
            # Clean photo URL
            photo_url = self._clean_url(driver_data.photo) if driver_data.photo else ""
            
            return {
                "id": driver_data.id,
                "name": cleaned_name,
                "team_id": team_id,
                "number": driver_number,
                "photo": photo_url,
                "nationality": cleaned_nationality,
                "points": max(0, driver_data.points),
                "position": max(1, driver_data.position) if driver_data.position else None,
                "created_at": datetime.now(),
                "updated_at": datetime.now()
            }
        except Exception as e:
            logger.error(f"Failed to transform driver data: {e}")
            raise
    
    def transform_constructor_data(self, constructor_data: ConstructorData, race_id: int) -> Dict[str, Any]:
        """Transform constructor data to database format"""
        try:
            # Clean and validate constructor data
            cleaned_name = self._clean_text(constructor_data.name)
            
            # Get team mapping data
            team_info = self.team_mapping.get(constructor_data.name, {})
            
            # Clean logo URL
            logo_url = self._clean_url(team_info.get("logo", ""))
            
            # Get team color
            team_color = team_info.get("color", "#000000")
            
            return {
                "id": constructor_data.id,
                "name": cleaned_name,
                "logo": logo_url,
                "color": team_color,
                "points": max(0, constructor_data.points),
                "position": max(1, constructor_data.position) if constructor_data.position else 1,
                "created_at": datetime.now(),
                "updated_at": datetime.now()
            }
        except Exception as e:
            logger.error(f"Failed to transform constructor data: {e}")
            raise
    
    def transform_lap_time_data(self, lap_time_data: LapTimeData, race_id: int) -> Dict[str, Any]:
        """Transform lap time data to database format"""
        try:
            # Validate and clean lap time data
            lap_number = max(1, lap_time_data.lap_number)
            lap_time = max(0.0, lap_time_data.time)
            
            # Clean sector times
            sector1 = max(0.0, lap_time_data.sector1) if lap_time_data.sector1 else None
            sector2 = max(0.0, lap_time_data.sector2) if lap_time_data.sector2 else None
            sector3 = max(0.0, lap_time_data.sector3) if lap_time_data.sector3 else None
            
            # Validate position
            position = max(1, lap_time_data.position) if lap_time_data.position else None
            
            return {
                "race_id": race_id,
                "driver_id": lap_time_data.driver_id,
                "lap_number": lap_number,
                "time": lap_time,
                "sector1": sector1,
                "sector2": sector2,
                "sector3": sector3,
                "position": position,
                "is_personal_best": bool(lap_time_data.is_personal_best),
                "created_at": datetime.now()
            }
        except Exception as e:
            logger.error(f"Failed to transform lap time data: {e}")
            raise
    
    def transform_telemetry_data(self, telemetry_data: TelemetryData, race_id: int) -> Dict[str, Any]:
        """Transform telemetry data to database format"""
        try:
            # Validate and clean telemetry data
            distance = max(0.0, telemetry_data.distance)
            speed = max(0.0, telemetry_data.speed)
            throttle = max(0.0, min(100.0, telemetry_data.throttle))
            brake = max(0.0, min(100.0, telemetry_data.brake))
            gear = max(1, min(8, telemetry_data.gear))
            rpm = max(0, telemetry_data.rpm)
            
            return {
                "race_id": race_id,
                "driver_id": telemetry_data.driver_id,
                "distance": distance,
                "speed": speed,
                "throttle": throttle,
                "brake": brake,
                "gear": gear,
                "rpm": rpm,
                "timestamp": telemetry_data.timestamp,
                "created_at": datetime.now()
            }
        except Exception as e:
            logger.error(f"Failed to transform telemetry data: {e}")
            raise
    
    def _transform_weather_data(self, weather_data: WeatherData) -> Dict[str, Any]:
        """Transform weather data to JSON format for database storage"""
        return {
            "temperature": max(-50.0, min(60.0, weather_data.temperature)),
            "humidity": max(0.0, min(100.0, weather_data.humidity)),
            "wind_speed": max(0.0, weather_data.wind_speed),
            "condition": weather_data.condition if weather_data.condition in ["sunny", "cloudy", "rainy", "night"] else "sunny"
        }
    
    def _clean_text(self, text: str) -> str:
        """Clean and normalize text data"""
        if not text:
            return ""
        
        # Remove extra whitespace
        cleaned = re.sub(r'\s+', ' ', text.strip())
        
        # Remove special characters that might cause issues
        cleaned = re.sub(r'[^\w\s\-.,()]', '', cleaned)
        
        return cleaned
    
    def _clean_url(self, url: str) -> str:
        """Clean and validate URL"""
        if not url:
            return ""
        
        # Basic URL validation
        if url.startswith(('http://', 'https://')):
            return url
        
        return f"https://{url}"
    
    def _resolve_team_id(self, team_name: str) -> int:
        """Resolve team name to team ID (placeholder implementation)"""
        # This would typically query the database to get the actual team ID
        # For now, return a placeholder based on team name
        team_id_mapping = {
            "Red Bull Racing": 1,
            "Mercedes": 2,
            "Ferrari": 3,
            "McLaren": 4,
            "Aston Martin": 5,
            "Alpine": 6,
            "Williams": 7,
            "AlphaTauri": 8,
            "Alfa Romeo": 9,
            "Haas": 10
        }
        return team_id_mapping.get(team_name, 1)
    
    def validate_transformed_data(self, data: Dict[str, Any], data_type: str) -> Tuple[bool, List[str]]:
        """Validate transformed data for quality and consistency"""
        errors = []
        
        try:
            if data_type == "race":
                errors.extend(self._validate_race_data(data))
            elif data_type == "driver":
                errors.extend(self._validate_driver_data(data))
            elif data_type == "constructor":
                errors.extend(self._validate_constructor_data(data))
            elif data_type == "lap_time":
                errors.extend(self._validate_lap_time_data(data))
            elif data_type == "telemetry":
                errors.extend(self._validate_telemetry_data(data))
            
            return len(errors) == 0, errors
        except Exception as e:
            logger.error(f"Validation error for {data_type}: {e}")
            return False, [f"Validation error: {str(e)}"]
    
    def _validate_race_data(self, data: Dict[str, Any]) -> List[str]:
        """Validate race data"""
        errors = []
        
        if not data.get("name"):
            errors.append("Race name is required")
        
        if not data.get("track"):
            errors.append("Track name is required")
        
        if not data.get("country"):
            errors.append("Country is required")
        
        if not data.get("date"):
            errors.append("Race date is required")
        
        if data.get("session_type") not in ["Practice", "Qualifying", "Race", "Sprint"]:
            errors.append("Invalid session type")
        
        return errors
    
    def _validate_driver_data(self, data: Dict[str, Any]) -> List[str]:
        """Validate driver data"""
        errors = []
        
        if not data.get("name"):
            errors.append("Driver name is required")
        
        if not data.get("team_id"):
            errors.append("Team ID is required")
        
        if not (1 <= data.get("number", 0) <= 99):
            errors.append("Driver number must be between 1 and 99")
        
        if data.get("points", 0) < 0:
            errors.append("Points cannot be negative")
        
        return errors
    
    def _validate_constructor_data(self, data: Dict[str, Any]) -> List[str]:
        """Validate constructor data"""
        errors = []
        
        if not data.get("name"):
            errors.append("Constructor name is required")
        
        if data.get("points", 0) < 0:
            errors.append("Points cannot be negative")
        
        if data.get("position", 0) < 1:
            errors.append("Position must be positive")
        
        return errors
    
    def _validate_lap_time_data(self, data: Dict[str, Any]) -> List[str]:
        """Validate lap time data"""
        errors = []
        
        if not data.get("race_id"):
            errors.append("Race ID is required")
        
        if not data.get("driver_id"):
            errors.append("Driver ID is required")
        
        if data.get("lap_number", 0) < 1:
            errors.append("Lap number must be positive")
        
        if data.get("time", 0) <= 0:
            errors.append("Lap time must be positive")
        
        return errors
    
    def _validate_telemetry_data(self, data: Dict[str, Any]) -> List[str]:
        """Validate telemetry data"""
        errors = []
        
        if not data.get("race_id"):
            errors.append("Race ID is required")
        
        if not data.get("driver_id"):
            errors.append("Driver ID is required")
        
        if data.get("distance", 0) < 0:
            errors.append("Distance cannot be negative")
        
        if data.get("speed", 0) < 0:
            errors.append("Speed cannot be negative")
        
        if not (0 <= data.get("throttle", 0) <= 100):
            errors.append("Throttle must be between 0 and 100")
        
        if not (0 <= data.get("brake", 0) <= 100):
            errors.append("Brake must be between 0 and 100")
        
        if not (1 <= data.get("gear", 0) <= 8):
            errors.append("Gear must be between 1 and 8")
        
        if data.get("rpm", 0) < 0:
            errors.append("RPM cannot be negative")
        
        return errors
