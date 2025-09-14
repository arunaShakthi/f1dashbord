"""
FastF1 Data Extraction Service

This module provides comprehensive data extraction functions for Formula 1 data
using the FastF1 library. It includes rate limiting, caching, and error handling.
"""

import fastf1
import pandas as pd
import redis
import json
import time
import logging
from typing import List, Optional, Dict, Any, Tuple
from datetime import datetime, timedelta
from functools import wraps
import os

from models import (
    RaceData, DriverData, ConstructorData, LapTimeData, 
    TelemetryData, SeasonData, WeatherData, to_dict
)

# Configure logging
logging.basicConfig(level=logging.INFO)
logger = logging.getLogger(__name__)


class RateLimiter:
    """Simple rate limiter to prevent API overload"""
    
    def __init__(self, max_requests: int = 10, time_window: int = 60):
        self.max_requests = max_requests
        self.time_window = time_window
        self.requests = []
    
    def can_make_request(self) -> bool:
        """Check if we can make a request without exceeding rate limit"""
        now = time.time()
        # Remove requests older than time window
        self.requests = [req_time for req_time in self.requests if now - req_time < self.time_window]
        
        return len(self.requests) < self.max_requests
    
    def record_request(self):
        """Record a request timestamp"""
        self.requests.append(time.time())
    
    def wait_if_needed(self):
        """Wait if rate limit would be exceeded"""
        while not self.can_make_request():
            time.sleep(1)


def rate_limit(max_requests: int = 10, time_window: int = 60):
    """Decorator to rate limit function calls"""
    limiter = RateLimiter(max_requests, time_window)
    
    def decorator(func):
        @wraps(func)
        def wrapper(*args, **kwargs):
            limiter.wait_if_needed()
            limiter.record_request()
            return func(*args, **kwargs)
        return wrapper
    return decorator


class FastF1DataExtractor:
    """Main class for extracting F1 data using FastF1"""
    
    def __init__(self, cache_dir: str = './cache', redis_client: Optional[redis.Redis] = None):
        self.cache_dir = cache_dir
        self.redis_client = redis_client
        
        # Enable FastF1 cache
        os.makedirs(cache_dir, exist_ok=True)
        fastf1.Cache.enable_cache(cache_dir)
        
        # Set FastF1 to use more detailed data
        fastf1.Cache.set_disabled(False)
        
        logger.info(f"FastF1 cache enabled at {cache_dir}")
    
    def _get_cache_key(self, prefix: str, **kwargs) -> str:
        """Generate cache key for Redis"""
        key_parts = [prefix]
        for k, v in sorted(kwargs.items()):
            key_parts.append(f"{k}:{v}")
        return "_".join(key_parts)
    
    def _get_from_cache(self, cache_key: str) -> Optional[Dict[str, Any]]:
        """Get data from Redis cache"""
        if not self.redis_client:
            return None
        
        try:
            cached = self.redis_client.get(cache_key)
            if cached:
                return json.loads(cached)
        except Exception as e:
            logger.warning(f"Cache read error: {e}")
        
        return None
    
    def _set_cache(self, cache_key: str, data: Dict[str, Any], ttl: int = 3600):
        """Set data in Redis cache"""
        if not self.redis_client:
            return
        
        try:
            self.redis_client.setex(cache_key, ttl, json.dumps(data, default=str))
        except Exception as e:
            logger.warning(f"Cache write error: {e}")
    
    @rate_limit(max_requests=5, time_window=60)
    def get_season_schedule(self, year: int) -> List[RaceData]:
        """Get complete season schedule for a given year"""
        cache_key = self._get_cache_key("season_schedule", year=year)
        cached = self._get_from_cache(cache_key)
        if cached:
            logger.info(f"Returning cached season schedule for {year}")
            return [RaceData(**race) for race in cached['races']]
        
        try:
            logger.info(f"Fetching season schedule for {year}")
            schedule = fastf1.get_event_schedule(year)
            
            races = []
            for idx, race in schedule.iterrows():
                try:
                    # Get a sample session to extract race data
                    session = fastf1.get_session(year, int(race['RoundNumber']), 'R')
                    race_data = RaceData.from_fastf1_session(session, int(race['RoundNumber']))
                    races.append(race_data)
                except Exception as e:
                    logger.warning(f"Failed to get race data for round {race['RoundNumber']}: {e}")
                    # Create basic race data from schedule
                    race_data = RaceData(
                        id=int(race['RoundNumber']),
                        name=race['EventName'],
                        track=race['Location'],
                        country=race['Country'],
                        country_code=race['Country'][:2].upper(),
                        date=race['EventDate'] if pd.notna(race['EventDate']) else datetime.now(),
                        session_type='Race',
                        weather=WeatherData(25.0, 60.0, 5.0, "sunny"),
                        status="upcoming"
                    )
                    races.append(race_data)
            
            # Cache for 1 hour
            self._set_cache(cache_key, {'races': [to_dict(race) for race in races]}, 3600)
            
            logger.info(f"Successfully fetched {len(races)} races for {year}")
            return races
            
        except Exception as e:
            logger.error(f"Failed to get season schedule for {year}: {e}")
            return []
    
    @rate_limit(max_requests=3, time_window=60)
    def get_race_data(self, year: int, race_id: int, session_type: str = 'R') -> Optional[RaceData]:
        """Get detailed race data for a specific race and session"""
        cache_key = self._get_cache_key("race_data", year=year, race_id=race_id, session=session_type)
        cached = self._get_from_cache(cache_key)
        if cached:
            logger.info(f"Returning cached race data for {year} race {race_id}")
            return RaceData(**cached)
        
        try:
            logger.info(f"Fetching race data for {year} race {race_id} session {session_type}")
            session = fastf1.get_session(year, race_id, session_type)
            session.load()
            
            race_data = RaceData.from_fastf1_session(session, race_id)
            
            # Cache for 30 minutes
            self._set_cache(cache_key, to_dict(race_data), 1800)
            
            return race_data
            
        except Exception as e:
            logger.error(f"Failed to get race data for {year} race {race_id}: {e}")
            return None
    
    @rate_limit(max_requests=3, time_window=60)
    def get_drivers_data(self, year: int, race_id: int, session_type: str = 'R') -> List[DriverData]:
        """Get driver data for a specific race session"""
        cache_key = self._get_cache_key("drivers_data", year=year, race_id=race_id, session=session_type)
        cached = self._get_from_cache(cache_key)
        if cached:
            logger.info(f"Returning cached drivers data for {year} race {race_id}")
            return [DriverData(**driver) for driver in cached['drivers']]
        
        try:
            logger.info(f"Fetching drivers data for {year} race {race_id} session {session_type}")
            session = fastf1.get_session(year, race_id, session_type)
            session.load()
            
            if session.results is None:
                logger.warning(f"No results available for {year} race {race_id} session {session_type}")
                return []
            
            drivers = []
            for idx, result in session.results.iterrows():
                driver_data = DriverData.from_fastf1_result(result, idx + 1)
                drivers.append(driver_data)
            
            # Cache for 15 minutes
            self._set_cache(cache_key, {'drivers': [to_dict(driver) for driver in drivers]}, 900)
            
            logger.info(f"Successfully fetched {len(drivers)} drivers for {year} race {race_id}")
            return drivers
            
        except Exception as e:
            logger.error(f"Failed to get drivers data for {year} race {race_id}: {e}")
            return []
    
    @rate_limit(max_requests=3, time_window=60)
    def get_constructors_data(self, year: int, race_id: int, session_type: str = 'R') -> List[ConstructorData]:
        """Get constructor data for a specific race session"""
        cache_key = self._get_cache_key("constructors_data", year=year, race_id=race_id, session=session_type)
        cached = self._get_from_cache(cache_key)
        if cached:
            logger.info(f"Returning cached constructors data for {year} race {race_id}")
            return [ConstructorData(**constructor) for constructor in cached['constructors']]
        
        try:
            logger.info(f"Fetching constructors data for {year} race {race_id} session {session_type}")
            session = fastf1.get_session(year, race_id, session_type)
            session.load()
            
            if session.results is None:
                logger.warning(f"No results available for {year} race {race_id} session {session_type}")
                return []
            
            # Group by team
            team_results = {}
            for idx, result in session.results.iterrows():
                team = result['TeamName']
                if team not in team_results:
                    team_results[team] = {
                        'name': team,
                        'drivers': [],
                        'points': 0,
                        'best_position': float('inf')
                    }
                
                position = int(result['Position']) if pd.notna(result['Position']) else 999
                driver_data = DriverData.from_fastf1_result(result, idx + 1)
                
                team_results[team]['drivers'].append(driver_data)
                team_results[team]['best_position'] = min(team_results[team]['best_position'], position)
            
            # Convert to ConstructorData objects
            constructors = []
            for idx, (team_name, data) in enumerate(sorted(team_results.items(), key=lambda x: x[1]['best_position'])):
                constructor = ConstructorData(
                    id=idx + 1,
                    name=team_name,
                    position=idx + 1,
                    points=0,  # Would need championship data
                    drivers=data['drivers'],
                    color="#000000",  # Default color
                    logo=""  # Would need team logo mapping
                )
                constructors.append(constructor)
            
            # Cache for 15 minutes
            self._set_cache(cache_key, {'constructors': [to_dict(constructor) for constructor in constructors]}, 900)
            
            logger.info(f"Successfully fetched {len(constructors)} constructors for {year} race {race_id}")
            return constructors
            
        except Exception as e:
            logger.error(f"Failed to get constructors data for {year} race {race_id}: {e}")
            return []
    
    @rate_limit(max_requests=2, time_window=60)
    def get_lap_times_data(self, year: int, race_id: int, session_type: str = 'R', 
                          driver_names: Optional[List[str]] = None) -> List[LapTimeData]:
        """Get lap times data for a specific race session"""
        cache_key = self._get_cache_key("lap_times_data", year=year, race_id=race_id, 
                                      session=session_type, drivers=','.join(driver_names or []))
        cached = self._get_from_cache(cache_key)
        if cached:
            logger.info(f"Returning cached lap times data for {year} race {race_id}")
            return [LapTimeData(**lap) for lap in cached['lap_times']]
        
        try:
            logger.info(f"Fetching lap times data for {year} race {race_id} session {session_type}")
            session = fastf1.get_session(year, race_id, session_type)
            session.load()
            
            if session.laps is None:
                logger.warning(f"No lap data available for {year} race {race_id} session {session_type}")
                return []
            
            # Filter by drivers if specified
            laps_data = session.laps
            if driver_names:
                laps_data = laps_data[laps_data['Driver'].isin(driver_names)]
            
            lap_times = []
            for idx, lap in laps_data.iterrows():
                if pd.notna(lap['LapTime']):
                    lap_time_data = LapTimeData.from_fastf1_lap(
                        lap, race_id, idx + 1, lap['Driver']
                    )
                    lap_times.append(lap_time_data)
            
            # Cache for 10 minutes
            self._set_cache(cache_key, {'lap_times': [to_dict(lap) for lap in lap_times]}, 600)
            
            logger.info(f"Successfully fetched {len(lap_times)} lap times for {year} race {race_id}")
            return lap_times
            
        except Exception as e:
            logger.error(f"Failed to get lap times data for {year} race {race_id}: {e}")
            return []
    
    @rate_limit(max_requests=1, time_window=60)
    def get_telemetry_data(self, year: int, race_id: int, session_type: str = 'R',
                          driver_name: str = 'VER', lap_number: int = 1) -> List[TelemetryData]:
        """Get telemetry data for a specific driver and lap"""
        cache_key = self._get_cache_key("telemetry_data", year=year, race_id=race_id,
                                      session=session_type, driver=driver_name, lap=lap_number)
        cached = self._get_from_cache(cache_key)
        if cached:
            logger.info(f"Returning cached telemetry data for {year} race {race_id} driver {driver_name}")
            return [TelemetryData(**point) for point in cached['telemetry']]
        
        try:
            logger.info(f"Fetching telemetry data for {year} race {race_id} driver {driver_name} lap {lap_number}")
            session = fastf1.get_session(year, race_id, session_type)
            session.load()
            
            # Get specific lap for driver
            driver_laps = session.laps.pick_driver(driver_name)
            if driver_laps.empty:
                logger.warning(f"No data found for driver {driver_name}")
                return []
            
            lap = driver_laps.pick_lap(lap_number)
            if lap is None:
                logger.warning(f"No data found for lap {lap_number}")
                return []
            
            # Get telemetry data
            telemetry = lap.get_telemetry()
            
            telemetry_data = []
            for idx, point in telemetry.iterrows():
                telemetry_point = TelemetryData.from_fastf1_telemetry(
                    point, race_id, 1, driver_name  # driver_id would need mapping
                )
                telemetry_data.append(telemetry_point)
            
            # Cache for 5 minutes
            self._set_cache(cache_key, {'telemetry': [to_dict(point) for point in telemetry_data]}, 300)
            
            logger.info(f"Successfully fetched {len(telemetry_data)} telemetry points for {year} race {race_id}")
            return telemetry_data
            
        except Exception as e:
            logger.error(f"Failed to get telemetry data for {year} race {race_id}: {e}")
            return []
    
    def get_historical_data(self, start_year: int, end_year: int) -> Dict[int, SeasonData]:
        """Get historical data for multiple seasons"""
        historical_data = {}
        
        for year in range(start_year, end_year + 1):
            logger.info(f"Fetching historical data for {year}")
            try:
                races = self.get_season_schedule(year)
                # Get drivers and constructors from the first race of the season
                if races:
                    drivers = self.get_drivers_data(year, 1, 'R')
                    constructors = self.get_constructors_data(year, 1, 'R')
                else:
                    drivers = []
                    constructors = []
                
                historical_data[year] = SeasonData(
                    year=year,
                    races=races,
                    drivers=drivers,
                    constructors=constructors
                )
                
                # Add delay between years to be respectful to the API
                time.sleep(2)
                
            except Exception as e:
                logger.error(f"Failed to get historical data for {year}: {e}")
                historical_data[year] = SeasonData(year=year, races=[], drivers=[], constructors=[])
        
        return historical_data
