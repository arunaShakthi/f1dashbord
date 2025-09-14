"""
Data Processing Pipeline

This module orchestrates the complete data processing pipeline from FastF1 extraction
to database storage, including transformation, validation, and error handling.
"""

import logging
from typing import List, Dict, Any, Optional, Tuple
from datetime import datetime
import json
import time

from data_extractor import FastF1DataExtractor
from data_transformer import DataTransformer
from database_integration import DatabaseIntegration
from models import RaceData, DriverData, ConstructorData, LapTimeData, TelemetryData

logger = logging.getLogger(__name__)


class DataProcessingPipeline:
    """Orchestrates the complete data processing pipeline"""
    
    def __init__(self, database_params: Dict[str, Any], redis_client=None):
        self.extractor = FastF1DataExtractor(redis_client=redis_client)
        self.transformer = DataTransformer()
        self.database = DatabaseIntegration(database_params)
        self.stats = {
            "races_processed": 0,
            "drivers_processed": 0,
            "constructors_processed": 0,
            "lap_times_processed": 0,
            "telemetry_points_processed": 0,
            "errors": 0,
            "start_time": None,
            "end_time": None
        }
    
    def process_race(self, year: int, race_id: int, session_type: str = 'R', 
                    include_telemetry: bool = True, max_telemetry_drivers: int = 3) -> Dict[str, Any]:
        """Process a complete race with all data types"""
        try:
            logger.info(f"Starting race processing for {year} race {race_id}")
            self.stats["start_time"] = datetime.now()
            
            # Extract data from FastF1
            race_data = self.extractor.get_race_data(year, race_id, session_type)
            if not race_data:
                raise ValueError(f"No race data found for {year} race {race_id}")
            
            drivers_data = self.extractor.get_drivers_data(year, race_id, session_type)
            constructors_data = self.extractor.get_constructors_data(year, race_id, session_type)
            lap_times_data = self.extractor.get_lap_times_data(year, race_id, session_type)
            
            telemetry_data = []
            if include_telemetry:
                # Get telemetry for first few drivers
                for driver in drivers_data[:max_telemetry_drivers]:
                    driver_telemetry = self.extractor.get_telemetry_data(
                        year, race_id, session_type, driver.abbreviation, 1
                    )
                    telemetry_data.extend(driver_telemetry)
            
            # Transform data to database format
            transformed_race = self.transformer.transform_race_data(race_data)
            transformed_drivers = []
            transformed_constructors = []
            transformed_lap_times = []
            transformed_telemetry = []
            
            # Transform constructors
            for constructor in constructors_data:
                transformed_constructor = self.transformer.transform_constructor_data(constructor, race_id)
                transformed_constructors.append(transformed_constructor)
            
            # Transform drivers
            for driver in drivers_data:
                transformed_driver = self.transformer.transform_driver_data(driver, race_id)
                # Add team name for reference
                transformed_driver['team_name'] = driver.team
                transformed_drivers.append(transformed_driver)
            
            # Transform lap times
            for lap_time in lap_times_data:
                transformed_lap_time = self.transformer.transform_lap_time_data(lap_time, race_id)
                # Add driver abbreviation for reference
                transformed_lap_time['driver_abbreviation'] = lap_time.driver_name
                transformed_lap_times.append(transformed_lap_time)
            
            # Transform telemetry
            for telemetry in telemetry_data:
                transformed_telemetry_point = self.transformer.transform_telemetry_data(telemetry, race_id)
                # Add driver abbreviation for reference
                transformed_telemetry_point['driver_abbreviation'] = telemetry.driver_name
                transformed_telemetry.append(transformed_telemetry_point)
            
            # Validate transformed data
            validation_results = self._validate_all_data(
                transformed_race, transformed_drivers, transformed_constructors,
                transformed_lap_times, transformed_telemetry
            )
            
            if not validation_results['is_valid']:
                logger.warning(f"Data validation warnings: {validation_results['warnings']}")
            
            # Store data in database
            result = self.database.process_race_data(
                transformed_race, transformed_drivers, transformed_constructors,
                transformed_lap_times, transformed_telemetry
            )
            
            # Update statistics
            self._update_stats(result)
            
            logger.info(f"Successfully processed race {race_id}: {result}")
            return result
            
        except Exception as e:
            logger.error(f"Failed to process race {race_id}: {e}")
            self.stats["errors"] += 1
            raise
    
    def process_season(self, year: int, include_telemetry: bool = False) -> Dict[str, Any]:
        """Process a complete season of races"""
        try:
            logger.info(f"Starting season processing for {year}")
            start_time = datetime.now()
            
            # Get season schedule
            races = self.extractor.get_season_schedule(year)
            
            results = {
                "year": year,
                "races_processed": 0,
                "races_failed": 0,
                "total_drivers": 0,
                "total_constructors": 0,
                "total_lap_times": 0,
                "total_telemetry_points": 0,
                "errors": []
            }
            
            for race in races:
                try:
                    logger.info(f"Processing race: {race.name}")
                    result = self.process_race(year, race.id, 'R', include_telemetry)
                    
                    results["races_processed"] += 1
                    results["total_drivers"] += result.get("drivers_inserted", 0)
                    results["total_constructors"] += result.get("constructors_inserted", 0)
                    results["total_lap_times"] += result.get("lap_times_inserted", 0)
                    results["total_telemetry_points"] += result.get("telemetry_points_inserted", 0)
                    
                    # Add delay between races to be respectful to the API
                    time.sleep(2)
                    
                except Exception as e:
                    logger.error(f"Failed to process race {race.id}: {e}")
                    results["races_failed"] += 1
                    results["errors"].append({
                        "race_id": race.id,
                        "race_name": race.name,
                        "error": str(e)
                    })
            
            end_time = datetime.now()
            results["processing_time"] = (end_time - start_time).total_seconds()
            
            logger.info(f"Season processing completed: {results}")
            return results
            
        except Exception as e:
            logger.error(f"Failed to process season {year}: {e}")
            raise
    
    def process_historical_data(self, start_year: int, end_year: int, 
                              include_telemetry: bool = False) -> Dict[str, Any]:
        """Process historical data for multiple seasons"""
        try:
            logger.info(f"Starting historical data processing from {start_year} to {end_year}")
            start_time = datetime.now()
            
            results = {
                "start_year": start_year,
                "end_year": end_year,
                "seasons_processed": 0,
                "seasons_failed": 0,
                "total_races": 0,
                "total_drivers": 0,
                "total_constructors": 0,
                "total_lap_times": 0,
                "total_telemetry_points": 0,
                "season_results": []
            }
            
            for year in range(start_year, end_year + 1):
                try:
                    logger.info(f"Processing season {year}")
                    season_result = self.process_season(year, include_telemetry)
                    
                    results["seasons_processed"] += 1
                    results["total_races"] += season_result["races_processed"]
                    results["total_drivers"] += season_result["total_drivers"]
                    results["total_constructors"] += season_result["total_constructors"]
                    results["total_lap_times"] += season_result["total_lap_times"]
                    results["total_telemetry_points"] += season_result["total_telemetry_points"]
                    results["season_results"].append(season_result)
                    
                    # Add delay between seasons
                    time.sleep(5)
                    
                except Exception as e:
                    logger.error(f"Failed to process season {year}: {e}")
                    results["seasons_failed"] += 1
                    results["season_results"].append({
                        "year": year,
                        "error": str(e)
                    })
            
            end_time = datetime.now()
            results["processing_time"] = (end_time - start_time).total_seconds()
            
            logger.info(f"Historical data processing completed: {results}")
            return results
            
        except Exception as e:
            logger.error(f"Failed to process historical data: {e}")
            raise
    
    def _validate_all_data(self, race_data: Dict[str, Any], drivers_data: List[Dict[str, Any]], 
                          constructors_data: List[Dict[str, Any]], lap_times_data: List[Dict[str, Any]], 
                          telemetry_data: List[Dict[str, Any]]) -> Dict[str, Any]:
        """Validate all transformed data"""
        warnings = []
        
        # Validate race data
        is_valid, race_errors = self.transformer.validate_transformed_data(race_data, "race")
        if not is_valid:
            warnings.extend([f"Race validation: {error}" for error in race_errors])
        
        # Validate drivers data
        for i, driver in enumerate(drivers_data):
            is_valid, driver_errors = self.transformer.validate_transformed_data(driver, "driver")
            if not is_valid:
                warnings.extend([f"Driver {i} validation: {error}" for error in driver_errors])
        
        # Validate constructors data
        for i, constructor in enumerate(constructors_data):
            is_valid, constructor_errors = self.transformer.validate_transformed_data(constructor, "constructor")
            if not is_valid:
                warnings.extend([f"Constructor {i} validation: {error}" for error in constructor_errors])
        
        # Validate lap times data
        for i, lap_time in enumerate(lap_times_data):
            is_valid, lap_time_errors = self.transformer.validate_transformed_data(lap_time, "lap_time")
            if not is_valid:
                warnings.extend([f"Lap time {i} validation: {error}" for error in lap_time_errors])
        
        # Validate telemetry data
        for i, telemetry in enumerate(telemetry_data):
            is_valid, telemetry_errors = self.transformer.validate_transformed_data(telemetry, "telemetry")
            if not is_valid:
                warnings.extend([f"Telemetry {i} validation: {error}" for error in telemetry_errors])
        
        return {
            "is_valid": len(warnings) == 0,
            "warnings": warnings
        }
    
    def _update_stats(self, result: Dict[str, Any]):
        """Update processing statistics"""
        self.stats["races_processed"] += 1
        self.stats["drivers_processed"] += result.get("drivers_inserted", 0)
        self.stats["constructors_processed"] += result.get("constructors_inserted", 0)
        self.stats["lap_times_processed"] += result.get("lap_times_inserted", 0)
        self.stats["telemetry_points_processed"] += result.get("telemetry_points_inserted", 0)
        self.stats["end_time"] = datetime.now()
    
    def get_processing_stats(self) -> Dict[str, Any]:
        """Get current processing statistics"""
        if self.stats["start_time"] and self.stats["end_time"]:
            processing_time = (self.stats["end_time"] - self.stats["start_time"]).total_seconds()
        else:
            processing_time = 0
        
        return {
            **self.stats,
            "processing_time_seconds": processing_time,
            "success_rate": (self.stats["races_processed"] / 
                           (self.stats["races_processed"] + self.stats["errors"])) * 100 
                           if (self.stats["races_processed"] + self.stats["errors"]) > 0 else 0
        }
    
    def reset_stats(self):
        """Reset processing statistics"""
        self.stats = {
            "races_processed": 0,
            "drivers_processed": 0,
            "constructors_processed": 0,
            "lap_times_processed": 0,
            "telemetry_points_processed": 0,
            "errors": 0,
            "start_time": None,
            "end_time": None
        }
    
    def cleanup_old_data(self, days_old: int = 30) -> int:
        """Clean up old data to manage database size"""
        return self.database.cleanup_old_data(days_old)
    
    def validate_data_consistency(self, race_id: int) -> Dict[str, Any]:
        """Validate data consistency for a race"""
        return self.database.validate_data_consistency(race_id)
    
    def get_race_data(self, race_id: int) -> Optional[Dict[str, Any]]:
        """Get complete race data from database"""
        return self.database.get_race_data(race_id)
    
    def close(self):
        """Close all connections and cleanup"""
        self.database.close()
        logger.info("Data processing pipeline closed")
